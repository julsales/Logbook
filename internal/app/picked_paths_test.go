package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPickedPathsRequireRejectsUnapprovedPath(t *testing.T) {
	picked := NewPickedPaths()
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("# Note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	err := picked.Require(path)
	if err == nil {
		t.Fatal("Require() error = nil, want rejection of unapproved path")
	}
	if !errors.Is(err, ErrPathNotPicked) && !strings.Contains(err.Error(), "picker") {
		t.Fatalf("Require() error = %v, want picker-approval rejection", err)
	}
}

func TestPickedPathsRememberAllowsCanonicalAliases(t *testing.T) {
	picked := NewPickedPaths()
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("# Note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	picked.Remember(path)
	alias := filepath.Join(dir, ".", "note.md")
	if err := picked.Require(alias); err != nil {
		t.Fatalf("Require(cleaned alias) error = %v", err)
	}
}

func TestPickedPathsRequireConsumesApproval(t *testing.T) {
	picked := NewPickedPaths()
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("# Note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	picked.Remember(path)
	if err := picked.Require(path); err != nil {
		t.Fatalf("Require() first use error = %v", err)
	}
	if err := picked.Require(path); err == nil {
		t.Fatal("Require() reused a consumed picker approval")
	} else if !errors.Is(err, ErrPathNotPicked) && !strings.Contains(err.Error(), "picker") {
		t.Fatalf("Require() second use error = %v, want picker rejection", err)
	}
}

func TestPickedPathsRequireWorkspaceCanBeReused(t *testing.T) {
	picked := NewPickedPaths()
	path := filepath.Join(t.TempDir(), "notes.sqlite3")
	picked.Remember(path)
	if err := picked.RequireWorkspace(path); err != nil {
		t.Fatalf("RequireWorkspace() first use error = %v", err)
	}
	if err := picked.RequireWorkspace(path); err != nil {
		t.Fatalf("RequireWorkspace() second use error = %v", err)
	}
}

func TestPickedPathsRememberIgnoresEmptyPath(t *testing.T) {
	picked := NewPickedPaths()
	picked.Remember("")
	picked.Remember("   ")

	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("# Note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := picked.Require(path); err == nil {
		t.Fatal("Require() accepted a path after remembering empty picker results")
	}
}

func TestPickedPathsZeroValueIsUsable(t *testing.T) {
	var picked PickedPaths
	path := filepath.Join(t.TempDir(), "notes.sqlite3")
	picked.Remember(path)
	if err := picked.Require(path); err != nil {
		t.Fatalf("Require() on zero value error = %v", err)
	}
}
