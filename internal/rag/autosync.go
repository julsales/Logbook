package rag

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"logbook/internal/ai"
)

// SyncEvent is the Wails event that reports background indexing state.
const SyncEvent = "rag:sync"

// Sync states carried by SyncState.Status.
const (
	SyncIdle    = "idle"
	SyncRunning = "running"
	SyncError   = "error"
)

// SyncState is the payload of SyncEvent. It never carries note content.
type SyncState struct {
	Status  string
	Done    int
	Total   int
	Message string
}

const (
	defaultDebounce   = 3 * time.Second
	defaultRetryFirst = 15 * time.Second
	defaultRetryMax   = 5 * time.Minute
)

// AutoSync keeps the note index current in the background. Note changes call
// Notify; a debounced pass then runs SyncNotes. Failed passes (for example
// while the embedding model is unavailable) are retried with backoff.
type AutoSync struct {
	svc        *Service
	emit       func(event string, payload any)
	logger     *slog.Logger
	debounce   time.Duration
	retryFirst time.Duration
	retryMax   time.Duration

	mu      sync.Mutex
	cancel  context.CancelFunc
	done    chan struct{}
	dirty   bool
	running bool
	state   SyncState
	current []chan struct{} // released when the pass in flight ends
	next    []chan struct{} // released when the next pass ends
	wake    chan struct{}
	flush   chan struct{}
}

// NewAutoSync builds a scheduler. emit may be nil.
func NewAutoSync(svc *Service, emit func(event string, payload any), logger *slog.Logger) *AutoSync {
	return &AutoSync{
		svc:        svc,
		emit:       emit,
		logger:     logger,
		debounce:   defaultDebounce,
		retryFirst: defaultRetryFirst,
		retryMax:   defaultRetryMax,
		state:      SyncState{Status: SyncIdle},
	}
}

// SetEmit sets the event sink. Call it before Start.
func (a *AutoSync) SetEmit(emit func(event string, payload any)) {
	a.emit = emit
}

// Start begins syncing for the current workspace and runs a catch-up pass.
// Calling it again restarts the loop, which is what opening another workspace does.
func (a *AutoSync) Start() {
	a.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.cancel = cancel
	a.done = make(chan struct{})
	a.wake = make(chan struct{}, 1)
	a.flush = make(chan struct{}, 1)
	a.dirty = true
	done, wake, flush := a.done, a.wake, a.flush
	a.mu.Unlock()

	go func() {
		defer close(done)
		a.loop(ctx, wake, flush)
	}()
	wake <- struct{}{}
}

// Stop ends the loop and waits for an in-flight pass to stop.
func (a *AutoSync) Stop() {
	a.mu.Lock()
	cancel, done := a.cancel, a.done
	a.cancel, a.done = nil, nil
	a.mu.Unlock()
	if cancel == nil {
		return
	}
	cancel()
	<-done
	a.mu.Lock()
	a.dirty = false
	a.running = false
	a.releaseLocked(&a.current)
	a.releaseLocked(&a.next)
	a.mu.Unlock()
}

// Notify marks the index stale. It is cheap and never blocks.
func (a *AutoSync) Notify() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel == nil {
		return
	}
	a.dirty = true
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

// Flush skips the debounce and waits until the index covers every change made
// before the call, or until ctx ends. Callers wanting a bounded wait pass a
// context with a deadline. A failed pass still releases the caller.
func (a *AutoSync) Flush(ctx context.Context) {
	a.mu.Lock()
	if a.cancel == nil || (!a.dirty && !a.running) {
		a.mu.Unlock()
		return
	}
	waiter := make(chan struct{})
	if a.dirty {
		a.next = append(a.next, waiter)
		select {
		case a.flush <- struct{}{}:
		default:
		}
	} else {
		a.current = append(a.current, waiter)
	}
	a.mu.Unlock()

	select {
	case <-waiter:
	case <-ctx.Done():
	}
}

// Resync marks the index stale and runs a pass now, without the debounce, and
// without waiting for the retry backoff of an earlier failed pass. It is for
// events that remove the reason a pass failed, such as the embedding model
// finishing its download or the local AI engine becoming ready. Before Start
// or after Stop it does nothing.
func (a *AutoSync) Resync() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel == nil {
		return
	}
	a.dirty = true
	select {
	case a.flush <- struct{}{}:
	default:
	}
}

// OnModelInstalled resyncs when the embedding model has just been downloaded:
// notes already chunked were waiting for it. Other models change nothing.
func (a *AutoSync) OnModelInstalled(model string) {
	if model == ai.EmbedModel {
		a.Resync()
	}
}

// Rebuild drops the note index and re-creates it in the background.
func (a *AutoSync) Rebuild() error {
	if err := a.svc.ResetNoteIndex(); err != nil {
		return err
	}
	a.Resync()
	return nil
}

// State returns the latest reported state.
func (a *AutoSync) State() SyncState {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state
}

func (a *AutoSync) loop(ctx context.Context, wake, flush chan struct{}) {
	var retry <-chan time.Time
	var failures int
	for {
		select {
		case <-ctx.Done():
			return
		case <-wake:
			if !a.waitDebounce(ctx, flush) {
				return
			}
		case <-flush:
		case <-retry:
		}
		retry = nil

		if err := a.runPass(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			failures++
			retry = time.After(a.backoff(failures))
			continue
		}
		failures = 0
	}
}

// waitDebounce returns false when ctx ends first.
func (a *AutoSync) waitDebounce(ctx context.Context, flush chan struct{}) bool {
	timer := time.NewTimer(a.debounce)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-flush:
	case <-timer.C:
	}
	return true
}

func (a *AutoSync) backoff(failures int) time.Duration {
	delay := a.retryFirst
	for i := 1; i < failures && delay < a.retryMax; i++ {
		delay *= 2
	}
	if delay > a.retryMax {
		delay = a.retryMax
	}
	return delay
}

func (a *AutoSync) runPass(ctx context.Context) error {
	a.mu.Lock()
	a.dirty = false
	a.running = true
	a.current, a.next = a.next, nil
	a.mu.Unlock()

	a.report(SyncState{Status: SyncRunning})
	report, err := a.svc.SyncNotes(ctx, func(done, total int) {
		a.report(SyncState{Status: SyncRunning, Done: done, Total: total})
	})

	a.mu.Lock()
	a.running = false
	a.releaseLocked(&a.current)
	a.mu.Unlock()

	switch {
	case ctx.Err() != nil:
		return err
	case err != nil:
		if a.logger != nil {
			a.logger.Warn("rag background sync failed", "pending", report.Pending)
		}
		a.report(SyncState{Status: SyncError, Message: "Indexing is waiting for the embedding model."})
		return err
	}
	if a.logger != nil && (report.Indexed+report.Removed+report.Embedded) > 0 {
		a.logger.Info("rag background sync finished", "indexed", report.Indexed, "removed", report.Removed, "embedded", report.Embedded)
	}
	a.report(SyncState{Status: SyncIdle})
	return nil
}

func (a *AutoSync) releaseLocked(waiters *[]chan struct{}) {
	for _, w := range *waiters {
		close(w)
	}
	*waiters = nil
}

func (a *AutoSync) report(state SyncState) {
	a.mu.Lock()
	a.state = state
	a.mu.Unlock()
	if a.emit != nil {
		a.emit(SyncEvent, state)
	}
}

// FreshRetriever retrieves like Service but first waits, for at most MaxWait,
// for pending indexing so a note written moments ago can be found.
type FreshRetriever struct {
	Service *Service
	Sync    *AutoSync
	MaxWait time.Duration
}

// Retrieve implements the general-chat retriever.
func (r FreshRetriever) Retrieve(ctx context.Context, query string, limit int) ([]Hit, error) {
	if r.Sync != nil {
		waitCtx, cancel := context.WithTimeout(ctx, r.MaxWait)
		r.Sync.Flush(waitCtx)
		cancel()
	}
	return r.Service.Retrieve(ctx, query, limit)
}
