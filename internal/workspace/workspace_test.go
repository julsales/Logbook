package workspace

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultWorkspacePathLivesInUserConfigDir(t *testing.T) {
	path, err := DefaultWorkspacePath()
	if err != nil {
		t.Fatalf("DefaultWorkspacePath() error = %v", err)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir() error = %v", err)
	}

	wantDir := filepath.Join(configDir, "Logbook")
	if filepath.Dir(path) != wantDir {
		t.Fatalf("DefaultWorkspacePath() dir = %q, want %q", filepath.Dir(path), wantDir)
	}
	if filepath.Base(path) != "workspace.sqlite3" {
		t.Fatalf("DefaultWorkspacePath() base = %q, want %q", filepath.Base(path), "workspace.sqlite3")
	}
}

func TestDefaultFilesDirLivesBesideDefaultWorkspace(t *testing.T) {
	path, err := DefaultFilesDir()
	if err != nil {
		t.Fatalf("DefaultFilesDir() error = %v", err)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir() error = %v", err)
	}

	want := filepath.Join(configDir, "Logbook", "files")
	if path != want {
		t.Fatalf("DefaultFilesDir() = %q, want %q", path, want)
	}
}

func TestOpenWorkspaceCreatesPhaseOneSchema(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := workspace.Close(); err != nil {
			t.Fatalf("workspace.Close() error = %v", err)
		}
	})

	assertTableExists(t, workspace.DB(), "workspaces")
	assertTableExists(t, workspace.DB(), "notes")
	assertTableExists(t, workspace.DB(), "tags")
	assertTableExists(t, workspace.DB(), "note_tags")
	assertTableExists(t, workspace.DB(), "imports")
	assertTableExists(t, workspace.DB(), "attachments")
	assertTableExists(t, workspace.DB(), "exports")
	assertTableExists(t, workspace.DB(), "settings")
	assertTableExists(t, workspace.DB(), "review_items")
	assertTableExists(t, workspace.DB(), "review_logs")

	assertIndexExists(t, workspace.DB(), "idx_notes_updated_at")
	assertIndexExists(t, workspace.DB(), "idx_notes_source_path")
	assertIndexExists(t, workspace.DB(), "idx_note_tags_tag_id")
	assertIndexExists(t, workspace.DB(), "idx_review_items_due_at")
	assertIndexExists(t, workspace.DB(), "idx_review_logs_item_id")
}

func TestCreateWorkspacePersistsMetadata(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	filesDir := filepath.Join(t.TempDir(), "markdown-notes")

	created, err := CreateWorkspaceWithFilesDir(workspacePath, "Research Notes", filesDir)
	if err != nil {
		t.Fatalf("CreateWorkspaceWithFilesDir() error = %v", err)
	}
	if err := created.Close(); err != nil {
		t.Fatalf("created.Close() error = %v", err)
	}

	opened, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := opened.Close(); err != nil {
			t.Fatalf("opened.Close() error = %v", err)
		}
	})

	metadata, err := opened.Metadata()
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}

	if metadata.Name != "Research Notes" {
		t.Fatalf("metadata.Name = %q, want %q", metadata.Name, "Research Notes")
	}
	if metadata.Path != workspacePath {
		t.Fatalf("metadata.Path = %q, want %q", metadata.Path, workspacePath)
	}
	if metadata.FilesPath != filesDir {
		t.Fatalf("metadata.FilesPath = %q, want %q", metadata.FilesPath, filesDir)
	}
	if info, err := os.Stat(filesDir); err != nil || !info.IsDir() {
		t.Fatalf("selected files dir was not created: info=%v err=%v", info, err)
	}
}

func TestCreateDefaultWorkspaceCreatesFilesDirectory(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	created, err := CreateDefaultWorkspace("Default Notes")
	if err != nil {
		t.Fatalf("CreateDefaultWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := created.Close(); err != nil {
			t.Fatalf("created.Close() error = %v", err)
		}
	})

	metadata, err := created.Metadata()
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}

	wantWorkspace := filepath.Join(configDir, "Logbook", "workspace.sqlite3")
	wantFilesDir := filepath.Join(configDir, "Logbook", "files")
	if metadata.Name != "Default Notes" {
		t.Fatalf("metadata.Name = %q, want %q", metadata.Name, "Default Notes")
	}
	if metadata.Path != wantWorkspace {
		t.Fatalf("metadata.Path = %q, want %q", metadata.Path, wantWorkspace)
	}
	if metadata.FilesPath != wantFilesDir {
		t.Fatalf("metadata.FilesPath = %q, want %q", metadata.FilesPath, wantFilesDir)
	}
	if info, err := os.Stat(wantFilesDir); err != nil || !info.IsDir() {
		t.Fatalf("default files dir was not created: info=%v err=%v", info, err)
	}
}

func TestCreateDefaultWorkspaceWithFilesDirUsesSelectedMarkdownDirectory(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	selectedFilesDir := filepath.Join(t.TempDir(), "chosen-md-folder")

	created, err := CreateDefaultWorkspaceWithFilesDir("Default Notes", selectedFilesDir)
	if err != nil {
		t.Fatalf("CreateDefaultWorkspaceWithFilesDir() error = %v", err)
	}
	t.Cleanup(func() {
		if err := created.Close(); err != nil {
			t.Fatalf("created.Close() error = %v", err)
		}
	})

	metadata, err := created.Metadata()
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}

	wantWorkspace := filepath.Join(configDir, "Logbook", "workspace.sqlite3")
	if metadata.Path != wantWorkspace {
		t.Fatalf("metadata.Path = %q, want %q", metadata.Path, wantWorkspace)
	}
	if metadata.FilesPath != selectedFilesDir {
		t.Fatalf("metadata.FilesPath = %q, want %q", metadata.FilesPath, selectedFilesDir)
	}
	if info, err := os.Stat(selectedFilesDir); err != nil || !info.IsDir() {
		t.Fatalf("selected files dir was not created: info=%v err=%v", info, err)
	}
}

func assertTableExists(t *testing.T, db *sql.DB, name string) {
	t.Helper()

	var found string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&found)
	if err != nil {
		t.Fatalf("expected table %q to exist: %v", name, err)
	}
}

func assertIndexExists(t *testing.T, db *sql.DB, name string) {
	t.Helper()

	var found string
	err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'index' AND name = ?`, name).Scan(&found)
	if err != nil {
		t.Fatalf("expected index %q to exist: %v", name, err)
	}
}

func TestOpenWorkspaceRejectsPathTraversal(t *testing.T) {
	vaultDir := t.TempDir()
	_ = filepath.Join(vaultDir, "workspace.sqlite3")

	traversalPath := vaultDir + "/sub/../../" + filepath.Base(vaultDir) + "/workspace.sqlite3"
	if _, err := OpenWorkspace(traversalPath); err == nil {
		t.Fatal("OpenWorkspace() with traversal path error = nil, want rejection")
	}
}

func TestOpenWorkspaceHardensDBPermissions(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := workspace.Close(); err != nil {
			t.Fatalf("workspace.Close() error = %v", err)
		}
	})

	info, err := os.Stat(workspacePath)
	if err != nil {
		t.Fatalf("Stat(workspacePath) error = %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("DB file perm = %04o, want %04o", perm, 0o600)
	}

	for _, suffix := range []string{"-wal", "-shm"} {
		suffixed := workspacePath + suffix
		info, err := os.Stat(suffixed)
		if err != nil {
			t.Fatalf("Stat(%s) error = %v, WAL/SHM should be pre-created", suffix, err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("%s file perm = %04o, want %04o", suffix, perm, 0o600)
		}
	}
}
