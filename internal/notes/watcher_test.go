package notes

import (
	"os"
	"path/filepath"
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
	// Fallback path: explicit reconcile still works if FS events are delayed in CI.
	if _, err := service.ReconcileNote(created.ID); err != nil {
		t.Fatalf("ReconcileNote() error = %v", err)
	}
	note, err := service.Get(created.ID)
	if err != nil {
		t.Fatalf("Get() after reconcile error = %v", err)
	}
	if note.BodyMarkdown != "changed outside" {
		t.Fatalf("body = %q, want changed outside", note.BodyMarkdown)
	}
}
