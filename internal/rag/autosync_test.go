package rag

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

func newTestAutoSync(t *testing.T) (*AutoSync, *Service, *recordingEmbedder, func(title, body string)) {
	t.Helper()
	auto, service, embedder, noteService, _ := newAutoSyncWorld(t)
	create := func(title, body string) {
		if _, err := noteService.Create(title, body); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}
	return auto, service, embedder, create
}

func newAutoSyncWorld(t *testing.T) (*AutoSync, *Service, *recordingEmbedder, *notes.Service, *dbtest.WorkspaceFixture) {
	t.Helper()
	service, noteService, fixture := newTestService(t)
	embedder := &recordingEmbedder{dims: 4}
	service.embedder = embedder
	service.SetNotes(noteService)
	auto := NewAutoSync(service, nil, nil)
	auto.debounce = 20 * time.Millisecond
	auto.retryFirst = 20 * time.Millisecond
	auto.retryMax = 40 * time.Millisecond
	noteService.SetOnChange(auto.Notify)
	t.Cleanup(auto.Stop)
	return auto, service, embedder, noteService, fixture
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

func TestAutoSync_embeddingModelInstalledSkipsTheDebounceAndTheBackoff(t *testing.T) {
	auto, service, _, create := newTestAutoSync(t)
	auto.debounce = time.Hour
	auto.retryFirst = time.Hour
	auto.retryMax = time.Hour
	var failing atomic.Bool
	failing.Store(true)
	service.embedder = toggleEmbedder{failing: &failing, inner: &recordingEmbedder{dims: 4}}
	auto.Start()
	waitFor(t, "initial pass", func() bool { return auto.State().Status == SyncIdle })
	create("Cells", "Mitochondria produce ATP.")
	auto.Flush(context.Background())
	waitFor(t, "waiting state", func() bool { return auto.State().Status == SyncError })

	failing.Store(false) // the embedding model finished downloading
	auto.OnModelInstalled(ai.EmbedModel)

	waitFor(t, "resync to embed the waiting note", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 1 && status.PendingSources == 0
	})
}

func TestAutoSync_otherModelsInstalledDoNotTriggerAPass(t *testing.T) {
	auto, service, _, create := newTestAutoSync(t)
	auto.debounce = time.Hour
	auto.retryFirst = time.Hour
	auto.retryMax = time.Hour
	var failing atomic.Bool
	failing.Store(true)
	service.embedder = toggleEmbedder{failing: &failing, inner: &recordingEmbedder{dims: 4}}
	auto.Start()
	waitFor(t, "initial pass", func() bool { return auto.State().Status == SyncIdle })
	create("Cells", "Mitochondria produce ATP.")
	auto.Flush(context.Background())
	waitFor(t, "waiting state", func() bool { return auto.State().Status == SyncError })
	failing.Store(false)

	auto.OnModelInstalled("qwen3:4b")

	time.Sleep(150 * time.Millisecond)
	if status, err := service.IndexStatus(); err != nil || status.PendingSources == 0 {
		t.Fatalf("status = %+v, err = %v: a chat model must not trigger indexing", status, err)
	}
}

func TestAutoSync_resyncBeforeStartIsIgnored(t *testing.T) {
	auto, _, _, _ := newTestAutoSync(t)
	auto.Resync() // must not panic or block
}

func TestAutoSync_burstOfChangesRunsOnePass(t *testing.T) {
	service, noteService, _ := newTestService(t)
	service.embedder = &recordingEmbedder{dims: 4}
	service.SetNotes(noteService)
	var mu sync.Mutex
	passes := 0
	auto := NewAutoSync(service, func(event string, payload any) {
		state, ok := payload.(SyncState)
		if !ok || state.Status != SyncRunning || state.Total != 0 || state.Done != 0 {
			return
		}
		mu.Lock()
		passes++
		mu.Unlock()
	}, nil)
	auto.debounce = 200 * time.Millisecond
	noteService.SetOnChange(auto.Notify)
	t.Cleanup(auto.Stop)
	auto.Start()
	waitFor(t, "initial pass", func() bool { return auto.State().Status == SyncIdle })
	mu.Lock()
	before := passes
	mu.Unlock()

	for _, title := range []string{"One", "Two", "Three"} {
		if _, err := noteService.Create(title, "Body of "+title); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}
	waitFor(t, "notes to be indexed", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 3
	})

	mu.Lock()
	defer mu.Unlock()
	if got := passes - before; got != 1 {
		t.Fatalf("passes after a burst of 3 creates = %d, want 1 (debounced)", got)
	}
}

func TestAutoSync_deleteRemovesTheNoteFromTheIndex(t *testing.T) {
	auto, service, _, noteService, _ := newAutoSyncWorld(t)
	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	auto.Start()
	waitFor(t, "note to be indexed", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 1
	})

	if err := noteService.Delete(note.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	waitFor(t, "orphan chunks to be dropped", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 0 && status.PendingSources == 0
	})
}

func TestAutoSync_startDropsNotesDeletedWhileClosed(t *testing.T) {
	auto, service, _, noteService, _ := newAutoSyncWorld(t)
	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	auto.Start()
	waitFor(t, "note to be indexed", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 1
	})
	auto.Stop()
	if err := noteService.Delete(note.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	auto.Start() // reopening the workspace compares the index with the notes
	waitFor(t, "catch-up to drop the orphan", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 0
	})
}

func TestAutoSync_startReembedsAfterTheIndexKeyChanges(t *testing.T) {
	auto, service, embedder, noteService, fixture := newAutoSyncWorld(t)
	if _, err := noteService.Create("Cells", "Mitochondria produce ATP."); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	auto.Start()
	waitFor(t, "note to be indexed", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 1
	})
	auto.Stop()
	// A workspace indexed before the current IndexModelKey (older prefix version).
	if _, err := fixture.DB().Exec(`UPDATE rag_embeddings SET model_id = 'nomic-embed-text'`); err != nil {
		t.Fatalf("simulate older index key: %v", err)
	}
	callsBefore := embedder.calls

	auto.Start()
	waitFor(t, "full re-embed under the current key", func() bool {
		status, err := service.IndexStatus()
		return err == nil && status.IndexedNotes == 1 && status.PendingSources == 0
	})
	if embedder.calls == callsBefore {
		t.Fatal("embedder was not called after the index key changed")
	}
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
