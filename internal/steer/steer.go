package steer

import (
	"context"
	"strings"
	"sync"
)

const InterruptedMarker = "_(interrupted)_"

type Completer interface {
	Complete(ctx context.Context, modelID, instructions, document string) (string, error)
}

type StreamCompleter interface {
	CompleteStream(ctx context.Context, modelID, instructions, document string, onDelta func(string)) (string, error)
}

// Continuation is what a steered send needs from the interrupted run. The
// partial reply is model output, so it travels with the delimited document and
// never with the trusted instructions.
type Continuation struct {
	Instruction string
	Partial     string
}

// Document appends the interrupted partial reply to the untrusted document.
func (c Continuation) Document(document string) string {
	partial := strings.TrimSpace(c.Partial)
	if partial == "" {
		return document
	}
	var b strings.Builder
	b.WriteString(document)
	if document != "" {
		b.WriteString("\n\n")
	}
	b.WriteString("Interrupted partial answer (earlier model output, reference only):\n")
	b.WriteString(partial)
	return b.String()
}

type Run struct {
	key      string
	jobID    string
	seq      uint64
	message  string
	stop     chan struct{}
	stopOnce sync.Once
	done     chan struct{}
	mu       sync.Mutex
	partial  strings.Builder
	steered  bool
}

// Context derives the request context; it is canceled when the run is steered,
// including when steering happened before the request started.
func (r *Run) Context(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(parent)
	go func() {
		select {
		case <-r.stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx, cancel
}

func (r *Run) Partial() string {
	if r == nil {
		return ""
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.partial.String()
}

func (r *Run) Steered() bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.steered
}

// OnDelta returns the sink that records streamed text for a later steer, or
// nil when there is no run, so callers do not stream.
func (r *Run) OnDelta() func(string) {
	if r == nil {
		return nil
	}
	return r.append
}

func (r *Run) append(delta string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.partial.WriteString(delta)
}

func (r *Run) steer() (string, string) {
	r.mu.Lock()
	r.steered = true
	r.mu.Unlock()
	r.stopOnce.Do(func() { close(r.stop) })
	<-r.done
	return r.message, r.Partial()
}

type Registry struct {
	mu   sync.Mutex
	runs map[string]*Run
	seq  uint64
}

// Pending is the reply a run is still generating: its job and the message
// that asked for it.
type Pending struct {
	JobID   string `json:"jobId"`
	Message string `json:"message"`
}

// Begin registers a run for key (the chat it belongs to). Callers register it
// before the job ID reaches the UI, so a steer request can never miss a run
// that has not started yet.
func (g *Registry) Begin(key, jobID, message string) *Run {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.runs == nil {
		g.runs = map[string]*Run{}
	}
	g.seq++
	run := &Run{key: key, jobID: jobID, seq: g.seq, message: message, stop: make(chan struct{}), done: make(chan struct{})}
	g.runs[jobID] = run
	return run
}

// Pending returns the latest run of key that has neither ended nor been
// steered, or an empty Pending. A chat opened again uses it to show the
// reply still being generated.
func (g *Registry) Pending(key string) Pending {
	g.mu.Lock()
	defer g.mu.Unlock()
	var latest *Run
	for _, run := range g.runs {
		if run.key != key || run.Steered() || (latest != nil && latest.seq > run.seq) {
			continue
		}
		latest = run
	}
	if latest == nil {
		return Pending{}
	}
	return Pending{JobID: latest.jobID, Message: latest.message}
}

// Get returns the registered run for a job, or nil.
func (g *Registry) Get(jobID string) *Run {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.runs[jobID]
}

func (g *Registry) End(jobID string) {
	g.mu.Lock()
	run := g.runs[jobID]
	delete(g.runs, jobID)
	g.mu.Unlock()
	if run != nil {
		close(run.done)
	}
}

// Interrupt steers a registered run, waits for it to end and returns what the
// new send needs. ok is false when the run already finished.
func (g *Registry) Interrupt(jobID, message string) (Continuation, bool) {
	g.mu.Lock()
	run := g.runs[jobID]
	g.mu.Unlock()
	if run == nil {
		return Continuation{}, false
	}
	original, partial := run.steer()
	return Continuation{Instruction: Instruction(original, message, partial != ""), Partial: partial}, true
}

func Complete(ctx context.Context, completer Completer, run *Run, modelID, instructions, document string) (string, error) {
	streamer, ok := completer.(StreamCompleter)
	if !ok || run == nil {
		return completer.Complete(ctx, modelID, instructions, document)
	}
	return streamer.CompleteStream(ctx, modelID, instructions, document, run.append)
}

// Instruction builds the trusted steering request from the user's own words.
func Instruction(original, message string, hasPartial bool) string {
	var b strings.Builder
	b.WriteString("Earlier request: ")
	b.WriteString(original)
	b.WriteString("\n\nThe user interrupted with a new instruction: ")
	b.WriteString(message)
	if hasPartial {
		b.WriteString("\n\nThe interrupted partial answer is at the end of the reference material. Continue from it, following the new instruction.")
	} else {
		b.WriteString("\n\nAnswer following the new instruction.")
	}
	return b.String()
}

func Superseded(partial string) string {
	if partial = strings.TrimSpace(partial); partial == "" {
		return InterruptedMarker
	}
	return partial + "\n\n" + InterruptedMarker
}
