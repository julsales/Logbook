//go:build !windows

package platform

import (
	"os"

	"golang.org/x/sys/unix"
)

// OpenNoFollow opens path for reading without following a final symlink.
func OpenNoFollow(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
}
