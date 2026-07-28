package notes

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"logbook/internal/testing/dbtest"
)

func TestWatcherStopIsIdempotent(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	watcher := NewWatcher(service, nil, nil)
	if err := watcher.Start(fixture.FilesDir, fixture.FilesDir); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	watcher.Stop()
	watcher.Stop()
}

func TestWatcherReconcilesExternalEdit(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	created, err := service.Create("Watch", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	watcher := NewWatcher(service, nil, nil)
	if err := watcher.Start(fixture.FilesDir, fixture.FilesDir); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	t.Cleanup(watcher.Stop)

	if err := os.WriteFile(filepath.Join(fixture.FilesDir, created.SourcePath), []byte("changed outside"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		note, err := service.Get(created.ID)
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if note.BodyMarkdown == "changed outside" {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("watcher did not reconcile external edit before deadline")
}

func TestWatcherPeriodicScanEmitsDoneEvent(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	service := NewService(staticWorkspaceProvider{workspace: fixture.Workspace})
	done := make(chan struct{}, 1)
	var once sync.Once
	watcher := NewWatcher(service, func(event string, _ any) {
		if event == "reconcile:done" {
			once.Do(func() { done <- struct{}{} })
		}
	}, nil)
	watcher.periodicEvery = 10 * time.Millisecond
	if err := watcher.Start(fixture.FilesDir, fixture.FilesDir); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	t.Cleanup(watcher.Stop)

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("periodic reconciliation did not emit reconcile:done")
	}
}
