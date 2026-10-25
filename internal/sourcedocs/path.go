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

	info, err := os.Lstat(abs)
	if err != nil {
		return "", fmt.Errorf("source does not exist: %s", raw)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", fmt.Errorf("source path escapes its declared root")
	}

	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("cannot resolve source path: %w", err)
	}

	resolvedAbs, err := filepath.Abs(resolved)
	if err != nil {
		return "", fmt.Errorf("cannot resolve source path: %w", err)
	}

	if !sameResolvedSourcePath(abs, resolvedAbs) {
		return "", fmt.Errorf("source path escapes its declared root")
	}

	return abs, nil
}

// sameResolvedSourcePath treats Windows 8.3 names and parent junctions as the
// same file, but still rejects a leaf symlink whose target is a different path.
func sameResolvedSourcePath(declared, resolved string) bool {
	declared = filepath.Clean(declared)
	resolved = filepath.Clean(resolved)
	if declared == resolved || strings.EqualFold(declared, resolved) {
		return true
	}
	a, err := os.Lstat(declared)
	if err != nil {
		return false
	}
	b, err := os.Lstat(resolved)
	if err != nil {
		return false
	}
	if a.Mode()&os.ModeSymlink != 0 || b.Mode()&os.ModeSymlink != 0 {
		return false
	}
	return os.SameFile(a, b)
}

func resolveManagedRel(filesDir, rel string) (string, error) {
	if strings.TrimSpace(rel) == "" {
		return "", fmt.Errorf("managed path is empty")
	}
	// Windows treats "/etc/passwd" as relative (no volume), so reject rooted paths explicitly.
	if filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" || strings.HasPrefix(filepath.ToSlash(rel), "/") {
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
