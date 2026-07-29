package platform

import (
	"os"
	"path/filepath"
)

// ResolveExistingPath resolves symlinks in the longest existing ancestor and
// appends any missing suffix. Errors other than a missing path fail closed.
func ResolveExistingPath(path string) (string, error) {
	return resolveExistingPathWith(path, filepath.EvalSymlinks)
}

func resolveExistingPathWith(path string, evalSymlinks func(string) (string, error)) (string, error) {
	current := filepath.Clean(path)
	var missing []string
	for {
		resolved, err := evalSymlinks(current)
		if err == nil {
			return filepath.Join(append([]string{resolved}, missing...)...), nil
		}
		if !os.IsNotExist(err) {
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
