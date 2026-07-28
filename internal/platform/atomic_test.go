package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAtomicCreateFromReaderWritesFile(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "large.pdf")
	if err := AtomicCreateFromReader(dest, strings.NewReader("streamed"), 0o600); err != nil {
		t.Fatalf("AtomicCreateFromReader() error = %v", err)
	}
	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "streamed" {
		t.Fatalf("content = %q, want streamed", content)
	}
}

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

func TestAtomicCreatePreservesExistingFile(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "file.md")
	if err := os.WriteFile(dest, []byte("original"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	err := AtomicCreate(dest, []byte("replacement"), 0o600)
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("AtomicCreate() error = %v, want fs.ErrExist", err)
	}
	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "original" {
		t.Fatalf("content = %q, want original", content)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".tmp" || len(e.Name()) >= 8 && e.Name()[:8] == ".atomic-" {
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

	publishErr := errors.New("publish failed")
	err := atomicReplace(dest, []byte("new"), 0o600, func(string, string) error {
		return publishErr
	})
	if err == nil {
		t.Fatal("expected publication failure")
	}

	content, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != string(original) {
		t.Fatalf("original file was modified: %q", string(content))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(dest) {
		t.Fatalf("entries = %v, want only %s", entries, filepath.Base(dest))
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
