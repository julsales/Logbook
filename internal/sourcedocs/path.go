package sourcedocs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateSourcePath(raw string) (string, error) {
	for _, part := range strings.Split(filepath.ToSlash(raw), "/") {
		if part == ".." {
			return "", fmt.Errorf("source path contains traversal components")
		}
	}

	clean := filepath.Clean(raw)
	abs, err := filepath.Abs(clean)
	if err != nil {
		return "", fmt.Errorf("cannot resolve source path: %w", err)
	}

	if _, err := os.Stat(abs); err != nil {
		return "", fmt.Errorf("source does not exist: %s", raw)
	}

	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("cannot resolve source path: %w", err)
	}

	resolvedAbs, err := filepath.Abs(resolved)
	if err != nil {
		return "", fmt.Errorf("cannot resolve source path: %w", err)
	}

	if resolvedAbs != abs {
		return "", fmt.Errorf("source path escapes its declared root")
	}

	return abs, nil
}
