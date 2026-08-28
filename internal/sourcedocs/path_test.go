package sourcedocs

import (
	"path/filepath"
	"testing"
)

func TestResolveManagedRelRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	if _, err := resolveManagedRel(root, "../secret.txt"); err == nil {
		t.Fatal("resolveManagedRel() error = nil, want traversal rejection")
	}
	if _, err := resolveManagedRel(root, "/etc/passwd"); err == nil {
		t.Fatal("resolveManagedRel() error = nil, want absolute path rejection")
	}
	got, err := resolveManagedRel(root, "kb/pdf/ab/doc.pdf.txt")
	if err != nil {
		t.Fatalf("resolveManagedRel() error = %v", err)
	}
	want := filepath.Join(root, "kb", "pdf", "ab", "doc.pdf.txt")
	if got != want {
		t.Fatalf("resolveManagedRel() = %q, want %q", got, want)
	}
}
