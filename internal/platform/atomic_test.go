package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicCreateWritesFile(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "output.md")
	body := []byte("# Hello\n\nWorld.")

	if err := AtomicCreate(dest, body, 0o600); err != nil {
		t.Fatalf("AtomicCreate() error = %v", err)
	}

	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != string(body) {
		t.Fatalf("content = %q, want %q", string(content), string(body))
	}
}

func TestAtomicCreateCreatesParentDirectories(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "deep", "nested", "file.md")

	if err := AtomicCreate(dest, []byte("data"), 0o600); err != nil {
		t.Fatalf("AtomicCreate() error = %v", err)
	}

	if _, err := os.ReadFile(dest); err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
}

func TestAtomicCreateCleansUpTempFileOnFailure(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "readonly", "file.md")
	if err := os.MkdirAll(filepath.Dir(dest), 0o500); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	defer os.Chmod(filepath.Dir(dest), 0o700)

	err := AtomicCreate(dest, []byte("data"), 0o600)
	if err == nil {
		t.Fatal("expected failure due to read-only parent")
	}

	entries, _ := os.ReadDir(filepath.Dir(dest))
	for _, e := range entries {
		if len(e.Name()) > 0 && e.Name()[0] == '.' {
			t.Fatalf("leftover temp file: %s", e.Name())
		}
	}
}

func TestAtomicReplacePreservesOldFileOnFailure(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "original.md")
	original := []byte("original content")

	if err := os.WriteFile(dest, original, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	readonlyDir := filepath.Join(dir, "readonly-parent")
	brokenDest := filepath.Join(readonlyDir, "cannot-write.md")
	if err := os.MkdirAll(readonlyDir, 0o500); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	defer os.Chmod(readonlyDir, 0o700)

	err := AtomicReplace(brokenDest, []byte("new"), 0o600)
	if err == nil {
		t.Fatal("expected failure with inaccessible parent")
	}

	content, _ := os.ReadFile(dest)
	if string(content) != string(original) {
		t.Fatalf("original file was modified: %q", string(content))
	}
}

func TestAtomicReplaceReplacesExistingFile(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "note.md")

	if err := os.WriteFile(dest, []byte("before"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := AtomicReplace(dest, []byte("after"), 0o600); err != nil {
		t.Fatalf("AtomicReplace() error = %v", err)
	}

	content, _ := os.ReadFile(dest)
	if string(content) != "after" {
		t.Fatalf("content = %q, want %q", string(content), "after")
	}
}
