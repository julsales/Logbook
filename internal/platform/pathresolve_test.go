package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveExistingPathFailsClosedWhenSymlinkResolutionIsDenied(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Logbook", "workspace.sqlite3")
	denied := errors.New("access denied")

	_, err := resolveExistingPathWith(path, func(string) (string, error) {
		return "", denied
	})
	if !errors.Is(err, denied) {
		t.Fatalf("resolveExistingPathWith() error = %v, want access denied", err)
	}
}

func TestResolveExistingPathPreservesMissingSuffixAfterCanonicalAncestor(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "Logbook", "workspace.sqlite3")

	resolved, err := resolveExistingPathWith(path, func(candidate string) (string, error) {
		if candidate == root {
			return strings.ToUpper(root), nil
		}
		return "", &os.PathError{Op: "eval", Path: candidate, Err: os.ErrNotExist}
	})
	if err != nil {
		t.Fatalf("resolveExistingPathWith() error = %v", err)
	}
	want := filepath.Join(strings.ToUpper(root), "Logbook", "workspace.sqlite3")
	if resolved != want {
		t.Fatalf("resolveExistingPathWith() = %q, want %q", resolved, want)
	}
}
