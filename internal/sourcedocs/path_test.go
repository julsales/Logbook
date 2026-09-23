package sourcedocs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateSourcePathAcceptsTempFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reference.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.4 approved"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := validateSourcePath(path)
	if err != nil {
		t.Fatalf("validateSourcePath() error = %v", err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != abs && !strings.EqualFold(got, abs) {
		t.Fatalf("validateSourcePath() = %q, want %q", got, abs)
	}
}

func TestValidateSourcePathRejectsLeafSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.pdf")
	if err := os.WriteFile(target, []byte("%PDF-1.4 target"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link.pdf")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlink not supported on this platform")
	}
	if _, err := validateSourcePath(link); err == nil {
		t.Fatal("validateSourcePath() error = nil, want symlink rejection")
	}
}

func TestSameResolvedSourcePath_equalFoldAndHardLink(t *testing.T) {
	if !sameResolvedSourcePath(`C:\Temp\file.pdf`, `c:\temp\file.pdf`) {
		t.Fatal("sameResolvedSourcePath() should treat drive-letter case as equal")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "reference.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.4 approved"), 0o600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias.pdf")
	if err := os.Link(path, alias); err != nil {
		t.Skip("hard links not supported on this platform")
	}
	if !sameResolvedSourcePath(path, alias) {
		t.Fatal("sameResolvedSourcePath() should accept hard-linked names of the same file")
	}
}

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
