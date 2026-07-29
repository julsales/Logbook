package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRestrictToCurrentUserMakesFileOwnerOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret.sqlite3")
	if err := os.WriteFile(path, []byte("data"), 0o666); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := RestrictToCurrentUser(path); err != nil {
		t.Fatalf("RestrictToCurrentUser() error = %v", err)
	}

	ok, err := IsRestrictedToCurrentUser(path)
	if err != nil {
		t.Fatalf("IsRestrictedToCurrentUser() error = %v", err)
	}
	if !ok {
		t.Fatal("file is not restricted to the current user after RestrictToCurrentUser()")
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("Stat() error = %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("POSIX file perm = %04o, want 0600", perm)
		}
	}
}

func TestRestrictToCurrentUserMakesDirectoryOwnerOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(path, 0o777); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}

	if err := RestrictToCurrentUser(path); err != nil {
		t.Fatalf("RestrictToCurrentUser() error = %v", err)
	}

	ok, err := IsRestrictedToCurrentUser(path)
	if err != nil {
		t.Fatalf("IsRestrictedToCurrentUser() error = %v", err)
	}
	if !ok {
		t.Fatal("directory is not restricted to the current user after RestrictToCurrentUser()")
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("Stat() error = %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o700 {
			t.Fatalf("POSIX directory perm = %04o, want 0700", perm)
		}
	}
}

func TestAccessControlFingerprintStableWhenUnchanged(t *testing.T) {
	path := t.TempDir()
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0o750); err != nil {
			t.Fatalf("Chmod() error = %v", err)
		}
	}

	first, err := AccessControlFingerprint(path)
	if err != nil {
		t.Fatalf("AccessControlFingerprint() error = %v", err)
	}
	second, err := AccessControlFingerprint(path)
	if err != nil {
		t.Fatalf("AccessControlFingerprint() second call error = %v", err)
	}
	if first != second {
		t.Fatalf("fingerprint changed without mutation: %q vs %q", first, second)
	}
	if first == "" {
		t.Fatal("fingerprint is empty")
	}
}
