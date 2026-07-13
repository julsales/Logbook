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

func (w *Workspace) DB() *sql.DB {
	return w.db
}

func (w *Workspace) Close() error {
	return w.db.Close()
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
	db, err := sql.Open(sqliteDriverName, cleanPath)
	if err != nil {
		return nil, fmt.Errorf("open workspace database: %w", err)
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

func hardenDBPermissions(dbPath string) error {
	if err := os.Chmod(dbPath, 0o600); err != nil {
		return fmt.Errorf("chmod database: %w", err)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		suffixed := dbPath + suffix
		if info, statErr := os.Stat(suffixed); statErr == nil {
			if info.Mode().Perm() != 0o600 {
				if err := os.Chmod(suffixed, 0o600); err != nil {
					return fmt.Errorf("chmod %s: %w", suffix, err)
				}
			}
		}
	}
	return nil
}