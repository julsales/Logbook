//go:build windows

package platform

import (
	"os"

	"golang.org/x/sys/windows"
)

func isReparsePoint(path string) bool {
	utf16Path, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attrs, err := windows.GetFileAttributes(utf16Path)
	if err != nil {
		return false
	}
	return attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// IsSymlinkOrReparse reports whether path is a symlink or Windows reparse
// point (including directory junctions).
func IsSymlinkOrReparse(path string, entry os.DirEntry) bool {
	if entry != nil && entry.Type()&os.ModeSymlink != 0 {
		return true
	}
	info, err := os.Lstat(path)
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		return true
	}
	return isReparsePoint(path)
}
