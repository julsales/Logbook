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
	if IsSymlinkOrReparse(path, nil) {
		return nil, fmt.Errorf("refusing to follow symlink or reparse point")
	}
	return os.Open(path)
}
