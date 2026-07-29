package workspace

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"logbook/internal/platform"
)

type Workspace struct {
	db *sql.DB
}

type WorkspaceMetadata struct {
	Name      string
	Path      string
	FilesPath string
}

func CreateDefaultWorkspace(name string) (*Workspace, error) {
	filesDir, err := DefaultFilesDir()
	if err != nil {
		return nil, err
	}

	return CreateDefaultWorkspaceWithFilesDir(name, filesDir)
}

func CreateDefaultWorkspaceWithFilesDir(name string, filesDir string) (*Workspace, error) {
	workspacePath, err := DefaultWorkspacePath()
	if err != nil {
		return nil, err
	}

	return CreateWorkspaceWithFilesDir(workspacePath, name, filesDir)
}

func OpenDefaultWorkspace() (*Workspace, error) {
	workspacePath, err := DefaultWorkspacePath()
	if err != nil {
		return nil, err
	}

	return OpenWorkspace(workspacePath)
}

func CreateWorkspace(path string, name string) (*Workspace, error) {
	filesDir, err := DefaultFilesDir()
	if err != nil {
		return nil, err
	}

	return CreateWorkspaceWithFilesDir(path, name, filesDir)
}

func CreateWorkspaceWithFilesDir(path string, name string, filesDir string) (*Workspace, error) {
	cleanFilesDir, err := prepareFilesDir(filesDir)
	if err != nil {
		return nil, err
	}

	workspace, err := OpenWorkspace(path)
	if err != nil {
		return nil, err
	}

	if _, err := workspace.db.Exec(`
INSERT INTO workspaces (id, name, path, files_path, updated_at)
VALUES (1, ?, ?, ?, CURRENT_TIMESTAMP)
ON CONFLICT(id) DO UPDATE SET
  name = excluded.name,
  path = excluded.path,
  files_path = excluded.files_path,
  updated_at = CURRENT_TIMESTAMP
`, name, path, cleanFilesDir); err != nil {
		_ = workspace.Close()
		return nil, fmt.Errorf("save workspace metadata: %w", err)
	}

	return workspace, nil
}

func OpenWorkspace(path string) (*Workspace, error) {
	cleanPath, err := resolveWorkspaceDatabasePath(path)
	if err != nil {
		return nil, err
	}

	if err := ensurePrivateStateDir(filepath.Dir(cleanPath)); err != nil {
		return nil, err
	}
	existed, err := prepareWorkspaceDatabase(cleanPath)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open(sqliteDriverName, cleanPath)
	if err != nil {
		return nil, fmt.Errorf("open workspace database: %w", err)
	}
	db.SetMaxOpenConns(1)

	if existed {
		if err := runQuickCheck(db); err != nil {
			db.Close()
			return nil, err
		}
	}

	workspace := &Workspace{db: db}
	if err := workspace.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}

	if err := hardenDBPermissions(cleanPath); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("harden workspace database permissions: %w", err)
	}

	return workspace, nil
}

func prepareWorkspaceDatabase(dbPath string) (bool, error) {
	_, statErr := os.Stat(dbPath)
	existed := statErr == nil
	if statErr != nil && !os.IsNotExist(statErr) {
		return false, fmt.Errorf("inspect workspace database: %w", statErr)
	}
	file, err := os.OpenFile(dbPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return false, fmt.Errorf("prepare workspace database: %w", err)
	}
	if err := file.Close(); err != nil {
		return false, fmt.Errorf("close workspace database file: %w", err)
	}
	if err := platform.RestrictToCurrentUser(dbPath); err != nil {
		return false, fmt.Errorf("harden workspace database permissions: %w", err)
	}
	return existed, nil
}

func ensurePrivateStateDir(dir string) error {
	_, err := os.Stat(dir)
	existed := err == nil
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect workspace directory: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create workspace directory: %w", err)
	}
	if existed {
		return nil
	}
	if err := platform.RestrictToCurrentUser(dir); err != nil {
		return fmt.Errorf("harden workspace directory permissions: %w", err)
	}
	return nil
}

func runQuickCheck(db *sql.DB) error {
	var result string
	if err := db.QueryRow(`PRAGMA quick_check`).Scan(&result); err != nil {
		return fmt.Errorf("integrity check: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("database integrity check failed: %s", result)
	}
	return nil
}

func hardenDBPermissions(dbPath string) error {
	if err := platform.RestrictToCurrentUser(dbPath); err != nil {
		return fmt.Errorf("restrict database: %w", err)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		suffixed := dbPath + suffix
		if _, err := os.Stat(suffixed); err == nil {
			if err := platform.RestrictToCurrentUser(suffixed); err != nil {
				return fmt.Errorf("restrict %s: %w", suffix, err)
			}
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("inspect %s: %w", suffix, err)
		}
	}
	return nil
}

func (w *Workspace) DB() *sql.DB {
	return w.db
}

func (w *Workspace) Close() error {
	return w.db.Close()
}

func (w *Workspace) Metadata() (WorkspaceMetadata, error) {
	var metadata WorkspaceMetadata
	err := w.db.QueryRow(`SELECT name, path, files_path FROM workspaces WHERE id = 1`).Scan(&metadata.Name, &metadata.Path, &metadata.FilesPath)
	if err != nil {
		return WorkspaceMetadata{}, fmt.Errorf("load workspace metadata: %w", err)
	}

	return metadata, nil
}
