//go:build !cgo

package workspace

import (
	"path/filepath"
	"testing"
)

func TestOpenWorkspaceUsesPureGoSQLiteWhenCGOIsDisabled(t *testing.T) {
	workspace, err := OpenWorkspace(filepath.Join(t.TempDir(), "workspace.sqlite3"))
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := workspace.Close(); err != nil {
			t.Fatalf("workspace.Close() error = %v", err)
		}
	})

	if sqliteDriverName != "sqlite" {
		t.Fatalf("sqliteDriverName = %q, want sqlite", sqliteDriverName)
	}
}
