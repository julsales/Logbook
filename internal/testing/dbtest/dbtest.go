package dbtest

import (
	"database/sql"
	"path/filepath"
	"testing"

	"logbook/internal/workspace"
)

type WorkspaceFixture struct {
	Workspace     *workspace.Workspace
	WorkspacePath string
	FilesDir      string
}

func NewWorkspace(t testing.TB) *WorkspaceFixture {
	t.Helper()

	root := t.TempDir()
	workspacePath := filepath.Join(root, "workspace.sqlite3")
	filesDir := filepath.Join(root, "files")

	opened, err := workspace.CreateWorkspaceWithFilesDir(workspacePath, "Test Workspace", filesDir)
	if err != nil {
		t.Fatalf("CreateWorkspaceWithFilesDir() error = %v", err)
	}
	t.Cleanup(func() {
		if err := opened.Close(); err != nil {
			t.Fatalf("workspace.Close() error = %v", err)
		}
	})

	return &WorkspaceFixture{
		Workspace:     opened,
		WorkspacePath: workspacePath,
		FilesDir:      filesDir,
	}
}

func (f *WorkspaceFixture) DB() *sql.DB {
	return f.Workspace.DB()
}
