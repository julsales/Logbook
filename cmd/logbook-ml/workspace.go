package main

import (
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"

	"logbook/internal/workspace"
)

const defaultExperimentWorkspace = "ml-experiments/workspace.sqlite3"

// staticWorkspace adapts an opened workspace to the services' provider shape.
type staticWorkspace struct{ ws *workspace.Workspace }

func (p staticWorkspace) Current() (*workspace.Workspace, error) { return p.ws, nil }

func workspaceFlag(fs *flag.FlagSet) *string {
	return fs.String("workspace", defaultExperimentWorkspace, "experiment workspace SQLite file (created if missing)")
}

// openExperimentWorkspace opens or creates a workspace dedicated to ML
// experiments so offline runs never touch the student's real workspace.
func openExperimentWorkspace(path string) (*workspace.Workspace, error) {
	if _, err := os.Stat(path); err == nil {
		return workspace.OpenWorkspace(path)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return workspace.CreateWorkspaceWithFilesDir(path, "ML experiments", filepath.Join(dir, "files"))
}
