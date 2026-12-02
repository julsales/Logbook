package rag

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func newTestAutoSync(t *testing.T) (*AutoSync, *Service, *recordingEmbedder, func(title, body string)) {
	t.Helper()
	service, noteService, _ := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder
	service.SetNotes(noteService)
	auto := NewAutoSync(service, nil, nil)
	auto.debounce = 20 * time.Millisecond
	auto.retryFirst = 20 * time.Millisecond
	auto.retryMax = 40 * time.Millisecond
	noteService.SetOnChange(auto.Notify)
	t.Cleanup(auto.Stop)
	create := func(title, body string) {
		if _, err := noteService.Create(title, body); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}
	return auto, service, embedder, create
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestAutoSync_indexesNewNoteInBackground(t *testing.T) {
	auto, service, _, create := newTestAutoSync(t)
	auto.Start()
	create("Cells", "Mitochondria produce ATP.")

	waitFor(t, "note to be indexed", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 1 && status.PendingSources == 0
	})
}

func TestAutoSync_startCatchesUpOnNotesWrittenWhileClosed(t *testing.T) {
	auto, service, _, create := newTestAutoSync(t)
	create("Cells", "Mitochondria produce ATP.") // before Start: nobody was listening
	auto.Start()

	waitFor(t, "catch-up pass", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 1
	})
}

func TestAutoSync_flushWaitsForPendingChange(t *testing.T) {
	auto, service, _, create := newTestAutoSync(t)
	auto.debounce = time.Hour // only Flush can trigger the pass
	auto.Start()
	waitFor(t, "initial pass", func() bool { return auto.State().Status == SyncIdle })
	create("Cells", "Mitochondria produce ATP.")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	auto.Flush(ctx)

	status, err := service.IndexStatus()
	if err != nil || status.IndexedNotes != 1 {
		t.Fatalf("after Flush: status=%+v err=%v, want the new note indexed", status, err)
	}
}

func TestAutoSync_flushReturnsWhenNothingIsPending(t *testing.T) {
	auto, _, _, _ := newTestAutoSync(t)
	auto.Start()
	waitFor(t, "initial pass", func() bool { return auto.State().Status == SyncIdle })

	done := make(chan struct{})
	go func() {
		auto.Flush(context.Background())
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Flush() blocked with nothing pending")
	}
}

func TestAutoSync_retriesAfterEmbedderFailure(t *testing.T) {
	auto, service, _, create := newTestAutoSync(t)
	var failing atomic.Bool
	failing.Store(true)
	service.embedder = toggleEmbedder{failing: &failing, inner: &recordingEmbedder{dims: 4}}
	auto.Start()
	create("Cells", "Mitochondria produce ATP.")

	waitFor(t, "error state", func() bool { return auto.State().Status == SyncError })
	failing.Store(false)
	waitFor(t, "retry to succeed", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 1 && status.PendingSources == 0
	})
}

func TestAutoSync_flushDoesNotBlockWhenEmbedderIsDown(t *testing.T) {
	auto, service, _, create := newTestAutoSync(t)
	service.embedder = failingEmbedder{err: context.DeadlineExceeded}
	auto.Start()
	create("Cells", "Mitochondria produce ATP.")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Now()
	auto.Flush(ctx)
	if time.Since(start) > time.Second {
		t.Fatal("Flush() waited for the retry instead of returning after the failed pass")
	}
}

func TestAutoSync_notifyBeforeStartIsIgnored(t *testing.T) {
	auto, _, _, _ := newTestAutoSync(t)
	auto.Notify() // must not panic or block
}

type toggleEmbedder struct {
	failing *atomic.Bool
	inner   Embedder
}

func (e toggleEmbedder) Embed(ctx context.Context, modelID string, texts []string) ([][]float32, error) {
	if e.failing.Load() {
		return nil, context.DeadlineExceeded
	}
	return e.inner.Embed(ctx, modelID, texts)
}
