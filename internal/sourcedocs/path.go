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

func resolveManagedRel(filesDir, rel string) (string, error) {
	if strings.TrimSpace(rel) == "" {
		return "", fmt.Errorf("managed path is empty")
	}
	if filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" {
		return "", fmt.Errorf("managed path must be relative")
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == ".." {
			return "", fmt.Errorf("managed path contains traversal components")
		}
	}
	root := filepath.Clean(filesDir)
	abs := filepath.Join(root, filepath.FromSlash(filepath.Clean(rel)))
	relBack, err := filepath.Rel(root, abs)
	if err != nil || relBack == ".." || strings.HasPrefix(relBack, ".."+string(filepath.Separator)) || filepath.IsAbs(relBack) {
		return "", fmt.Errorf("managed path escapes vault")
	}
	return abs, nil
}
