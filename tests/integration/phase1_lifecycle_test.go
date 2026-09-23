package integration_test

import (
	"os"
	"path/filepath"
	"testing"

	"logbook/internal/export"
	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWS struct{ w *workspace.Workspace }

func (s staticWS) Current() (*workspace.Workspace, error) { return s.w, nil }

func TestPhase1LocalLifecycle(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWS{w: fixture.Workspace}
	noteSvc := notes.NewService(provider)
	exportSvc := export.NewService(noteSvc, provider, nil)

	created, err := noteSvc.Create("Lifecycle", "original body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(fixture.FilesDir, created.SourcePath), []byte("external edit"), 0o600); err != nil {
		t.Fatalf("external edit: %v", err)
	}
	if _, err := noteSvc.ReconcileNote(created.ID); err != nil {
		t.Fatalf("ReconcileNote() error = %v", err)
	}
	got, err := noteSvc.Get(created.ID)
	if err != nil || got.BodyMarkdown != "external edit" {
		t.Fatalf("reconciled note = %+v err=%v", got, err)
	}
	dest := filepath.Join(t.TempDir(), "out.md")
	if err := exportSvc.ExportMarkdown(created.ID, dest); err != nil {
		t.Fatalf("ExportMarkdown() error = %v", err)
	}
	exported, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}
	if string(exported) != "external edit" {
		t.Fatalf("exported body = %q, want %q", exported, "external edit")
	}
}
