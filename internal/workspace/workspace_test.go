package workspace

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenWorkspaceRejectsFutureSchemaWithoutMutation(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "future.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if _, err := db.Exec(`CREATE TABLE workspaces (id INTEGER PRIMARY KEY); PRAGMA user_version = 99;`); err != nil {
		t.Fatalf("prepare future database: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := os.Chmod(workspacePath, 0o666); err != nil {
		t.Fatalf("Chmod() error = %v", err)
	}

	if _, err := OpenWorkspace(workspacePath); !errors.Is(err, ErrUnsupportedSchemaVersion) {
		t.Fatalf("OpenWorkspace() error = %v, want ErrUnsupportedSchemaVersion", err)
	}
	if info, err := os.Stat(workspacePath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("future database permissions = %v, err = %v, want 0600 before rejection", info, err)
	}

	db, err = sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("reopen future database: %v", err)
	}
	defer db.Close()
	if columnExists(t, db, "workspaces", "files_path") {
		t.Fatal("future database was mutated before rejection")
	}
}

func TestOpenWorkspaceRejectsCorruptDatabaseWithoutChangingContent(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "corrupt.sqlite3")
	corrupt := []byte("not a sqlite database")
	if err := os.WriteFile(workspacePath, corrupt, 0o666); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := OpenWorkspace(workspacePath); err == nil {
		t.Fatal("OpenWorkspace() accepted corrupt database")
	}
	content, err := os.ReadFile(workspacePath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !bytes.Equal(content, corrupt) {
		t.Fatalf("corrupt database changed before rejection: %q", content)
	}
	if info, err := os.Stat(workspacePath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("corrupt database permissions = %v, err = %v, want 0600", info, err)
	}
}

func TestOpenWorkspaceConfiguresActiveConnection(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "configured.sqlite3")
	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	if got := workspace.DB().Stats().MaxOpenConnections; got != 1 {
		t.Fatalf("MaxOpenConnections = %d, want 1", got)
	}
	pragmas := map[string]any{
		"foreign_keys": 1,
		"journal_mode": "wal",
		"cache_size":   10000,
	}
	for pragma, want := range pragmas {
		var got any
		if err := workspace.DB().QueryRow(`PRAGMA ` + pragma).Scan(&got); err != nil {
			t.Fatalf("read PRAGMA %s: %v", pragma, err)
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Fatalf("PRAGMA %s = %v, want %v", pragma, got, want)
		}
	}
}

func TestOpenWorkspaceUpgradesVersionOneAndPreservesData(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "legacy.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	schema, err := os.ReadFile(filepath.Join("..", "..", "migrations", "sqlite", "001_phase_one.sql"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("apply legacy schema: %v", err)
	}
	if _, err := db.Exec(`
INSERT INTO workspaces (id, name, path, files_path) VALUES (1, 'Legacy', 'legacy.sqlite3', 'files');
INSERT INTO notes (id, title, body_markdown, source_type, source_path) VALUES (7, 'Preserved', 'body', 'manual', '7-preserved.md');
PRAGMA user_version = 1;
`); err != nil {
		t.Fatalf("prepare legacy data: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()

	var title string
	if err := workspace.DB().QueryRow(`SELECT title FROM notes WHERE id = 7`).Scan(&title); err != nil {
		t.Fatalf("read preserved note: %v", err)
	}
	if title != "Preserved" {
		t.Fatalf("title = %q, want Preserved", title)
	}
	for _, column := range []string{"content_hash", "file_status", "last_reconciled_at"} {
		if !columnExists(t, workspace.DB(), "notes", column) {
			t.Fatalf("notes.%s missing after migration", column)
		}
	}
	var version int
	if err := workspace.DB().QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if version != 2 {
		t.Fatalf("user_version = %d, want 2", version)
	}
}

func TestOpenWorkspaceCompletesPartiallyAppliedUnversionedMigration(t *testing.T) {
	workspacePath := filepath.Join(t.TempDir(), "partial.sqlite3")
	db, err := sql.Open(sqliteDriverName, workspacePath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	schema, err := os.ReadFile(filepath.Join("..", "..", "migrations", "sqlite", "001_phase_one.sql"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("apply legacy schema: %v", err)
	}
	if _, err := db.Exec(`ALTER TABLE notes ADD COLUMN content_hash TEXT NOT NULL DEFAULT ''; PRAGMA user_version = 0;`); err != nil {
		t.Fatalf("prepare partial migration: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	workspace, err := OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()
	for _, column := range []string{"content_hash", "file_status", "last_reconciled_at"} {
		if !columnExists(t, workspace.DB(), "notes", column) {
			t.Fatalf("notes.%s missing after partial migration recovery", column)
		}
	}
	var version int
	if err := workspace.DB().QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	if version != 2 {
		t.Fatalf("user_version = %d, want 2", version)
	}
}

func columnExists(t *testing.T, db *sql.DB, table string, column string) bool {
	t.Helper()
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		t.Fatalf("inspect %s columns: %v", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, pk int
		var name, columnType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &pk); err != nil {
			t.Fatalf("scan %s columns: %v", table, err)
		}
		if name == column {
			return true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate %s columns: %v", table, err)
	}
	return false
}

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
			t.Skipf("Stat(%s) — WAL/SHM not yet created by SQLite: %v", suffix, err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("%s file perm = %04o, want %04o", suffix, perm, 0o600)
		}
	}
}

func TestOpenWorkspaceDoesNotChangeExistingParentPermissions(t *testing.T) {
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o750); err != nil {
		t.Fatalf("Chmod() error = %v", err)
	}
	workspace, err := OpenWorkspace(filepath.Join(parent, "notes.sqlite3"))
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	defer workspace.Close()
	info, err := os.Stat(parent)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if got := info.Mode().Perm(); got != 0o750 {
		t.Fatalf("parent permissions = %04o, want unchanged 0750", got)
	}
}
