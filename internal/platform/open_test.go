package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenNoFollowOpensRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	f, err := OpenNoFollow(path)
	if err != nil {
		t.Fatalf("OpenNoFollow() error = %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })

	got := make([]byte, 5)
	n, err := f.Read(got)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if n != 5 || string(got) != "hello" {
		t.Fatalf("Read() = %q, want %q", got[:n], "hello")
	}
}

func TestOpenRegularNoFollowOpensRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	f, err := OpenRegularNoFollow(path)
	if err != nil {
		t.Fatalf("OpenRegularNoFollow() error = %v", err)
	}
	t.Cleanup(func() { _ = f.Close() })

	got := make([]byte, 5)
	n, err := f.Read(got)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if n != 5 || string(got) != "hello" {
		t.Fatalf("Read() = %q, want %q", got[:n], "hello")
	}
}

func TestOpenRegularNoFollowRejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	f, err := OpenRegularNoFollow(dir)
	if err == nil {
		_ = f.Close()
		t.Fatal("OpenRegularNoFollow() error = nil, want directory rejection")
	}
}

func TestOpenNoFollowRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real.md")
	if err := os.WriteFile(target, []byte("secret"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	f, err := OpenNoFollow(link)
	if err == nil {
		_ = f.Close()
		t.Fatal("OpenNoFollow() error = nil, want symlink rejection")
	}

	f, err = OpenRegularNoFollow(link)
	if err == nil {
		_ = f.Close()
		t.Fatal("OpenRegularNoFollow() error = nil, want symlink rejection")
	}
}
