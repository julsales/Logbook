package workspace

import (
	"fmt"
	"path/filepath"
	"strings"

	"logbook/internal/platform"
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

	resolved, err := platform.ResolveExistingPath(cleanPath)
	if err != nil {
		return "", fmt.Errorf("resolve workspace parent path: %w", err)
	}

	return resolved, nil
}
