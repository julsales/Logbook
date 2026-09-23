//go:build !windows

package sourcedocs

import (
	"os"
	"path/filepath"
)

func hasRedirectingAncestor(path string) bool {
	current := filepath.Dir(path)
	for {
		info, err := os.Lstat(current)
		if err == nil && info.Mode()&os.ModeSymlink != 0 {
			return true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return false
		}
		current = parent
	}
}
