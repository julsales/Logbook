//go:build !windows

package platform

import (
	"fmt"
	"os"
)

func restrictToCurrentUser(path string, isDir bool) error {
	perm := os.FileMode(0o600)
	if isDir {
		perm = 0o700
	}
	if err := os.Chmod(path, perm); err != nil {
		return err
	}
	return nil
}

func isRestrictedToCurrentUser(path string, isDir bool) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	want := os.FileMode(0o600)
	if isDir {
		want = 0o700
	}
	return info.Mode().Perm() == want, nil
}

func accessControlFingerprint(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("mode:%04o", info.Mode().Perm()), nil
}
