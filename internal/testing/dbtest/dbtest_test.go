package dbtest

import (
	"os"
	"testing"
)

func TestNewWorkspaceCreatesWorkspaceAndFilesDir(t *testing.T) {
	fixture := NewWorkspace(t)

	metadata, err := fixture.Workspace.Metadata()
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}
	if metadata.Name != "Test Workspace" {
		t.Fatalf("metadata.Name = %q, want %q", metadata.Name, "Test Workspace")
	}
	if metadata.Path != fixture.WorkspacePath {
		t.Fatalf("metadata.Path = %q, want %q", metadata.Path, fixture.WorkspacePath)
	}
	if metadata.FilesPath != fixture.FilesDir {
		t.Fatalf("metadata.FilesPath = %q, want %q", metadata.FilesPath, fixture.FilesDir)
	}
	if info, err := os.Stat(fixture.FilesDir); err != nil || !info.IsDir() {
		t.Fatalf("files dir missing: info=%v err=%v", info, err)
	}

	var found string
	err = fixture.DB().QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, "notes").Scan(&found)
	if err != nil {
		t.Fatalf("expected notes table to exist: %v", err)
	}
}
