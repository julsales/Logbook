package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestRenameNoReplaceMovesAFile(t *testing.T) {
	dir := t.TempDir()
	from := filepath.Join(dir, "a.md")
	to := filepath.Join(dir, "b.md")
	if err := os.WriteFile(from, []byte("moved"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RenameNoReplace(from, to); err != nil {
		t.Fatalf("RenameNoReplace() error = %v", err)
	}
	if _, err := os.Lstat(from); !os.IsNotExist(err) {
		t.Fatalf("source still there: %v", err)
	}
	if body, err := os.ReadFile(to); err != nil || string(body) != "moved" {
		t.Fatalf("destination = %q, %v", body, err)
	}
}

func TestRenameNoReplaceNeverReplacesAFile(t *testing.T) {
	dir := t.TempDir()
	from := filepath.Join(dir, "a.md")
	to := filepath.Join(dir, "b.md")
	if err := os.WriteFile(from, []byte("moved"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, []byte("already here"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RenameNoReplace(from, to); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("RenameNoReplace() error = %v, want fs.ErrExist", err)
	}
	if body, err := os.ReadFile(to); err != nil || string(body) != "already here" {
		t.Fatalf("destination changed: %q, %v", body, err)
	}
	if body, err := os.ReadFile(from); err != nil || string(body) != "moved" {
		t.Fatalf("source changed: %q, %v", body, err)
	}
}
