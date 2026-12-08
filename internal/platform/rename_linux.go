//go:build linux

package platform

import (
	"errors"

	"golang.org/x/sys/unix"
)

func renameNoReplace(from string, to string) error {
	err := unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE)
	// Some filesystems (older kernels, network and FUSE mounts) lack the flag.
	if errors.Is(err, unix.EINVAL) || errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EOPNOTSUPP) {
		return linkThenRemove(from, to)
	}
	return err
}
