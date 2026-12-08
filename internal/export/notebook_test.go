package export

import (
	"os"
	"path/filepath"
	"testing"

	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

func TestExportNotebookKeepsTheFolderStructure(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	exportSvc := NewService(notesSvc, provider, nil)
	root, _ := notesSvc.CreateIn("Plan", "plan", "Biology")
	nested, _ := notesSvc.CreateIn("Cells", "cells", "Biology/Cells")
	dest := t.TempDir()

	result, err := exportSvc.ExportNotebook("Biology", []int64{root.ID, nested.ID}, dest)
	if err != nil {
		t.Fatalf("ExportNotebook() error = %v", err)
	}
	if result.Notes != 2 || result.Folder != filepath.Join(dest, "Biology") {
		t.Fatalf("result = %+v", result)
	}
	if body, err := os.ReadFile(filepath.Join(dest, "Biology", filepath.Base(root.SourcePath))); err != nil || string(body) != "plan" {
		t.Fatalf("root note = %q, %v", body, err)
	}
	if body, err := os.ReadFile(filepath.Join(dest, "Biology", "Cells", filepath.Base(nested.SourcePath))); err != nil || string(body) != "cells" {
		t.Fatalf("section note = %q, %v", body, err)
	}
}

func TestExportNotebookNeverWritesIntoAnExistingFolder(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	exportSvc := NewService(notesSvc, provider, nil)
	note, _ := notesSvc.CreateIn("Plan", "plan", "Biology")
	dest := t.TempDir()
	existing := filepath.Join(dest, "Biology", filepath.Base(note.SourcePath))
	if err := os.MkdirAll(filepath.Dir(existing), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(existing, []byte("older export"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	result, err := exportSvc.ExportNotebook("Biology", []int64{note.ID}, dest)
	if err != nil {
		t.Fatalf("ExportNotebook() error = %v", err)
	}
	if result.Folder != filepath.Join(dest, "Biology 2") {
		t.Fatalf("result.Folder = %q, want a new numbered folder", result.Folder)
	}
	if body, _ := os.ReadFile(existing); string(body) != "older export" {
		t.Fatalf("an existing file was overwritten: %q", body)
	}
}

func TestExportNotebookExportsLooseNotesAndRejectsBadInput(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	exportSvc := NewService(notesSvc, provider, nil)
	loose, _ := notesSvc.Create("Reading list", "books")
	other, _ := notesSvc.CreateIn("History", "wars", "History")
	dest := t.TempDir()

	result, err := exportSvc.ExportNotebook("", []int64{loose.ID}, dest)
	if err != nil {
		t.Fatalf("ExportNotebook(loose) error = %v", err)
	}
	if body, err := os.ReadFile(filepath.Join(result.Folder, filepath.Base(loose.SourcePath))); err != nil || string(body) != "books" {
		t.Fatalf("loose note = %q, %v", body, err)
	}
	if filepath.Base(result.Folder) != "Loose notes" {
		t.Fatalf("result.Folder = %q, want a Loose notes folder", result.Folder)
	}

	if _, err := exportSvc.ExportNotebook("Biology", []int64{other.ID}, dest); err == nil {
		t.Fatal("exporting a note of another notebook should fail")
	}
	if _, err := exportSvc.ExportNotebook("../Biology", nil, dest); err == nil {
		t.Fatal("a notebook name with traversal should fail")
	}
	if _, err := exportSvc.ExportNotebook("Biology", nil, filepath.Join(dest, "missing")); err == nil {
		t.Fatal("a destination that is not a folder should fail")
	}
}
