package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPickedPathHelpersAreUnexported(t *testing.T) {
	typ := reflect.TypeOf(&App{})
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		if name == "RememberPickedPath" || name == "RequirePickedPath" || name == "RequirePickedWorkspacePath" {
			t.Fatalf("%s is exported and would become a Wails binding", name)
		}
	}
}

func TestRequirePickedPathRejectsUnapprovedPath(t *testing.T) {
	app := NewApp()
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("# Note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	err := app.requirePickedPath(path)
	if err == nil {
		t.Fatal("requirePickedPath() error = nil, want rejection of unapproved path")
	}
	if !errors.Is(err, errPathNotPicked) && !strings.Contains(err.Error(), "picker") {
		t.Fatalf("requirePickedPath() error = %v, want picker-approval rejection", err)
	}
}

func TestRememberPickedPathAllowsCanonicalAliases(t *testing.T) {
	app := NewApp()
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("# Note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	app.rememberPickedPath(path)
	alias := filepath.Join(dir, ".", "note.md")
	if err := app.requirePickedPath(alias); err != nil {
		t.Fatalf("requirePickedPath(cleaned alias) error = %v", err)
	}
}

func TestRequirePickedPathConsumesApproval(t *testing.T) {
	app := NewApp()
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("# Note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	app.rememberPickedPath(path)
	if err := app.requirePickedPath(path); err != nil {
		t.Fatalf("requirePickedPath() first use error = %v", err)
	}
	if err := app.requirePickedPath(path); err == nil {
		t.Fatal("requirePickedPath() reused a consumed picker approval")
	} else if !errors.Is(err, errPathNotPicked) && !strings.Contains(err.Error(), "picker") {
		t.Fatalf("requirePickedPath() second use error = %v, want picker rejection", err)
	}
}

func TestRequirePickedWorkspacePathCanBeReused(t *testing.T) {
	app := NewApp()
	path := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(path)
	if err := app.requirePickedWorkspacePath(path); err != nil {
		t.Fatalf("requirePickedWorkspacePath() first use error = %v", err)
	}
	if err := app.requirePickedWorkspacePath(path); err != nil {
		t.Fatalf("requirePickedWorkspacePath() second use error = %v", err)
	}
}

func TestRememberPickedPathIgnoresEmptyPath(t *testing.T) {
	app := NewApp()
	app.rememberPickedPath("")
	app.rememberPickedPath("   ")

	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("# Note"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := app.requirePickedPath(path); err == nil {
		t.Fatal("requirePickedPath() accepted a path after remembering empty picker results")
	}
}

func TestImportFileRejectsPathNotChosenByPicker(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	sourcePath := filepath.Join(t.TempDir(), "sneaky.md")
	if err := os.WriteFile(sourcePath, []byte("# Sneaky"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := app.ImportFile(sourcePath); err == nil {
		t.Fatal("ImportFile() error = nil, want picker-approval rejection")
	}
}
