package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"logbook/internal/platform"
)

func DefaultWorkspacePath() (string, error) {
	return platform.WorkspaceDatabasePath()
}

func DefaultFilesDir() (string, error) {
	return platform.WorkspaceFilesDir()
}

func prepareFilesDir(filesDir string) (string, error) {
	parts := strings.Split(filepath.ToSlash(filesDir), "/")
	for _, part := range parts {
		if part == ".." {
			return "", fmt.Errorf("files directory contains traversal components")
		}
	}

	cleanFilesDir, err := filepath.Abs(filesDir)
	if err != nil {
		return "", fmt.Errorf("resolve files directory: %w", err)
	}

	resolved, err := filepath.EvalSymlinks(cleanFilesDir)
	if err == nil {
		cleanFilesDir = resolved
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("resolve files directory: %w", err)
	}

	if err := os.MkdirAll(cleanFilesDir, 0o700); err != nil {
		return "", fmt.Errorf("create files directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(cleanFilesDir, ".logbook", "attachments"), 0o700); err != nil {
		return "", fmt.Errorf("create attachments directory: %w", err)
	}

	return cleanFilesDir, nil
}
