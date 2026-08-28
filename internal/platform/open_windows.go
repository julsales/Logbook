//go:build windows

package platform

import (
	"fmt"
	"os"
)

// OpenNoFollow opens path for reading without following a final symlink
// or reparse point. Windows has no portable O_NOFOLLOW equivalent, so this
// Lstats then opens and still rejects symlink/reparse paths.
func OpenNoFollow(path string) (*os.File, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.Mode()&os.ModeIrregular != 0 {
		return nil, fmt.Errorf("refusing to follow symlink or reparse point")
	}
	return os.Open(path)
}
