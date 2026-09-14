package notes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadVaultFileLimitedRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.md")
	if err := os.WriteFile(target, []byte("secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	if _, _, err := readVaultFileLimited(link, 64); err == nil {
		t.Fatal("readVaultFileLimited() error = nil, want symlink rejection")
	}
}

func TestReadVaultFileLimitedRejectsOversize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "huge.md")
	if err := os.WriteFile(path, []byte("abcdefghij"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if _, _, err := readVaultFileLimited(path, 4); err == nil {
		t.Fatal("readVaultFileLimited() error = nil, want size cap")
	} else if !strings.Contains(err.Error(), "byte limit") {
		t.Fatalf("readVaultFileLimited() error = %v, want byte limit", err)
	}
}

func TestReadVaultFileLimitedReadsRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	body, info, err := readVaultFileLimited(path, 64)
	if err != nil {
		t.Fatalf("readVaultFileLimited() error = %v", err)
	}
	if string(body) != "hello" {
		t.Fatalf("body = %q, want hello", body)
	}
	if !info.Mode().IsRegular() {
		t.Fatal("info is not a regular file")
	}
}
