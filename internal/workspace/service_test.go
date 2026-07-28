package workspace

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceRejectsWorkspaceWhenFilesDirectoryIsMissing(t *testing.T) {
	root := t.TempDir()
	workspacePath := filepath.Join(root, "workspace.sqlite3")
	filesDir := filepath.Join(root, "notes")

	created, err := CreateWorkspaceWithFilesDir(workspacePath, "Study Notes", filesDir)
	if err != nil {
		t.Fatalf("CreateWorkspaceWithFilesDir() error = %v", err)
	}
	if err := created.Close(); err != nil {
		t.Fatalf("created.Close() error = %v", err)
	}
	if err := os.RemoveAll(filesDir); err != nil {
		t.Fatalf("RemoveAll(filesDir) error = %v", err)
	}

	service := NewService(slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, err = service.OpenWorkspace(workspacePath)
	if !errors.Is(err, ErrWorkspaceFilesDirUnavailable) {
		t.Fatalf("OpenWorkspace() error = %v, want ErrWorkspaceFilesDirUnavailable", err)
	}
	if !strings.Contains(err.Error(), ErrWorkspaceFilesDirUnavailable.Error()+":") {
		t.Fatalf("OpenWorkspace() error = %q, want preserved filesystem cause", err)
	}
	if _, err := service.Current(); err == nil {
		t.Fatal("Current() error = nil, want workspace to remain closed")
	}
}

func TestServiceTreatsEmptyDatabaseAsUnconfiguredWorkspace(t *testing.T) {
	service := NewService(slog.New(slog.NewTextHandler(io.Discard, nil)))

	_, err := service.OpenWorkspace(filepath.Join(t.TempDir(), "workspace.sqlite3"))
	if !errors.Is(err, ErrWorkspaceNotConfigured) {
		t.Fatalf("OpenWorkspace() error = %v, want ErrWorkspaceNotConfigured", err)
	}
}
