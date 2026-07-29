package platform

import (
	"fmt"
	"os"
)

// RestrictToCurrentUser limits path access to the current user.
// On POSIX this is chmod 0600 for files and 0700 for directories.
// On Windows this installs a protected owner-only DACL.
func RestrictToCurrentUser(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("inspect path for owner restriction: %w", err)
	}
	if err := restrictToCurrentUser(path, info.IsDir()); err != nil {
		return fmt.Errorf("restrict %s to current user: %w", path, err)
	}
	return nil
}

// IsRestrictedToCurrentUser reports whether path is inaccessible to other users,
// matching the POSIX 0600 (file) / 0700 (directory) guarantee.
func IsRestrictedToCurrentUser(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, fmt.Errorf("inspect path for owner restriction: %w", err)
	}
	ok, err := isRestrictedToCurrentUser(path, info.IsDir())
	if err != nil {
		return false, fmt.Errorf("check owner restriction for %s: %w", path, err)
	}
	return ok, nil
}

// AccessControlFingerprint returns a stable description of path access control
// used to detect unintended permission mutations.
func AccessControlFingerprint(path string) (string, error) {
	fp, err := accessControlFingerprint(path)
	if err != nil {
		return "", fmt.Errorf("fingerprint access control for %s: %w", path, err)
	}
	return fp, nil
}
