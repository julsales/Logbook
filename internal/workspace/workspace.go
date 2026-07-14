package workspace

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	cleanPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve workspace path: %w", err)
	}

	parts := strings.Split(filepath.ToSlash(path), "/")
	for _, part := range parts {
		if part == ".." {
			return nil, fmt.Errorf("workspace path contains traversal components")
		}
	}

	parent := filepath.Dir(cleanPath)
	resolvedParent, err := filepath.EvalSymlinks(parent)
	if err == nil {
		cleanPath = filepath.Join(resolvedParent, filepath.Base(cleanPath))
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("resolve workspace parent path: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(cleanPath), 0o700); err != nil {
		return nil, fmt.Errorf("create workspace directory: %w", err)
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
	parent := filepath.Dir(dbPath)
	if err := os.Chmod(parent, 0o700); err != nil {
		return false, fmt.Errorf("harden workspace directory permissions: %w", err)
	}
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
	if err := os.Chmod(dbPath, 0o600); err != nil {
		return false, fmt.Errorf("harden workspace database permissions: %w", err)
	}
	return existed, nil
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
	if err := os.Chmod(dbPath, 0o600); err != nil {
		return fmt.Errorf("chmod database: %w", err)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		suffixed := dbPath + suffix
		if info, err := os.Stat(suffixed); err == nil {
			if info.Mode().Perm() != 0o600 {
				if err := os.Chmod(suffixed, 0o600); err != nil {
					return fmt.Errorf("chmod %s: %w", suffix, err)
				}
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
