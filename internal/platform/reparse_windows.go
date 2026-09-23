//go:build windows

package platform

import (
	"os"

	"golang.org/x/sys/windows"
)

// IsSymlinkOrReparse reports whether path is a symlink or Windows reparse
// point (including directory junctions).
func IsSymlinkOrReparse(path string, entry os.DirEntry) bool {
	if entry != nil {
		mode := entry.Type()
		if mode&os.ModeSymlink != 0 || mode&os.ModeIrregular != 0 {
			return true
		}
	}
	info, err := os.Lstat(path)
	if err == nil && (info.Mode()&os.ModeSymlink != 0 || info.Mode()&os.ModeIrregular != 0) {
		return true
	}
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
