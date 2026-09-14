//go:build windows

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestIsSymlinkOrReparseDetectsDirectoryJunction(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(target, "secret.md"), []byte("# Secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	junction := filepath.Join(root, "junction")
	cmd := exec.Command("cmd", "/c", "mklink", "/J", junction, target)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("directory junction not creatable: %v (%s)", err, out)
	}

	info, err := os.Lstat(junction)
	if err != nil {
		t.Fatalf("Lstat() error = %v", err)
	}
	entry := fileInfoDirEntry{info}
	if !IsSymlinkOrReparse(junction, entry) {
		t.Fatal("IsSymlinkOrReparse() = false, want true for directory junction")
	}
}

func TestOpenNoFollowRejectsDirectoryJunction(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(target, "secret.md"), []byte("# Secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	junction := filepath.Join(root, "junction")
	cmd := exec.Command("cmd", "/c", "mklink", "/J", junction, target)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("directory junction not creatable: %v (%s)", err, out)
	}

	f, err := OpenNoFollow(junction)
	if err == nil {
		_ = f.Close()
		t.Fatal("OpenNoFollow() error = nil, want junction rejection")
	}
}
