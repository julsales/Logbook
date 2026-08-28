//go:build !windows

package platform

import "os"

// IsSymlinkOrReparse reports whether path is a symlink. ModeSymlink is
// sufficient on unix; Windows reparse points are handled in the windows file.
func IsSymlinkOrReparse(path string, entry os.DirEntry) bool {
	if entry != nil && entry.Type()&os.ModeSymlink != 0 {
		return true
	}
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}
