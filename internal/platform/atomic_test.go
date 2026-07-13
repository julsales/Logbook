package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicReplaceCreatesFile(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "output.md")

	if err := AtomicReplace(dest, []byte("hello world"), 0o600); err != nil {
		t.Fatalf("AtomicReplace() error = %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "hello world" {
		t.Fatalf("content = %q, want %q", string(data), "hello world")
	}
}

func TestAtomicReplaceOverwritesExisting(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "output.md")

	if err := os.WriteFile(dest, []byte("old content"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := AtomicReplace(dest, []byte("new content"), 0o600); err != nil {
		t.Fatalf("AtomicReplace() error = %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "new content" {
		t.Fatalf("content = %q, want %q", string(data), "new content")
	}
}

func TestAtomicCreateRejectsExisting(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "output.md")

	if err := os.WriteFile(dest, []byte("old content"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if err := AtomicCreate(dest, []byte("new content"), 0o600); err == nil {
		t.Fatal("AtomicCreate() error = nil, want error for existing file")
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "old content" {
		t.Fatalf("original content = %q, was modified", string(data))
	}
}

func TestAtomicCreateCreatesNewFile(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "output.md")

	if err := AtomicCreate(dest, []byte("fresh"), 0o600); err != nil {
		t.Fatalf("AtomicCreate() error = %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(data) != "fresh" {
		t.Fatalf("content = %q, want %q", string(data), "fresh")
	}
}

func TestAtomicReplaceCleanupNoTempResidue(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "output.md")

	if err := AtomicReplace(dest, []byte("data"), 0o600); err != nil {
		t.Fatalf("AtomicReplace() error = %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	found := false
	for _, e := range entries {
		if e.Name() != filepath.Base(dest) {
			t.Errorf("unexpected residual file: %s", e.Name())
		} else {
			found = true
		}
	}
	if !found {
		t.Error("destination file not found after atomic replace")
	}
}