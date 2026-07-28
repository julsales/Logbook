package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func resolveWorkspaceDatabasePath(path string) (string, error) {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for _, part := range parts {
		if part == ".." {
			return "", fmt.Errorf("workspace path contains traversal components")
		}
	}

	cleanPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve workspace path: %w", err)
	}

	resolved, err := resolveExistingPath(cleanPath)
	if err != nil {
		return "", fmt.Errorf("resolve workspace parent path: %w", err)
	}

	return resolved, nil
}

func resolveExistingPath(path string) (string, error) {
	current := filepath.Clean(path)
	var missing []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			return filepath.Join(append([]string{resolved}, missing...)...), nil
		}
		if !os.IsNotExist(err) {
			if info, statErr := os.Stat(current); statErr == nil && info.IsDir() {
				return filepath.Join(append([]string{current}, missing...)...), nil
			}
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		missing = append([]string{filepath.Base(current)}, missing...)
		current = parent
	}
}
