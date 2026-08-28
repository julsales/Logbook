package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsSymlinkOrReparseDetectsFileSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.md")
	if err := os.WriteFile(target, []byte("real"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	var linkEntry os.DirEntry
	for _, entry := range entries {
		if entry.Name() == "link.md" {
			linkEntry = entry
			break
		}
	}
	if linkEntry == nil {
		t.Fatal("symlink dir entry not found")
	}
	if !IsSymlinkOrReparse(link, linkEntry) {
		t.Fatal("IsSymlinkOrReparse() = false, want true for file symlink")
	}
}

func TestIsSymlinkOrReparseDetectsDirectorySymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "realdir")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	link := filepath.Join(dir, "linkdir")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	var linkEntry os.DirEntry
	for _, entry := range entries {
		if entry.Name() == "linkdir" {
			linkEntry = entry
			break
		}
	}
	if linkEntry == nil {
		t.Fatal("symlink dir entry not found")
	}
	if !IsSymlinkOrReparse(link, linkEntry) {
		t.Fatal("IsSymlinkOrReparse() = false, want true for directory symlink")
	}
}

func TestIsSymlinkOrReparseRejectsRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("Lstat() error = %v", err)
	}
	entry := fileInfoDirEntry{info}
	if IsSymlinkOrReparse(path, entry) {
		t.Fatal("IsSymlinkOrReparse() = true, want false for regular file")
	}
}

type fileInfoDirEntry struct {
	info os.FileInfo
}

func (e fileInfoDirEntry) Name() string               { return e.info.Name() }
func (e fileInfoDirEntry) IsDir() bool                { return e.info.IsDir() }
func (e fileInfoDirEntry) Type() os.FileMode          { return e.info.Mode().Type() }
func (e fileInfoDirEntry) Info() (os.FileInfo, error) { return e.info, nil }
