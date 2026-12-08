package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	appinfra "logbook/internal/app"
	"logbook/internal/notebooks"
)

func newWorkspaceApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	if _, err := app.CreateDefaultWorkspace("Field Notes"); err != nil {
		t.Fatalf("CreateDefaultWorkspace() error = %v", err)
	}
	t.Cleanup(func() { _ = app.CloseWorkspace() })
	return app
}

func TestImportDialogMethodsRejectPathsThePickerDidNotReturn(t *testing.T) {
	app := newWorkspaceApp(t)
	folder := t.TempDir()
	file := filepath.Join(folder, "note.md")
	if err := os.WriteFile(file, []byte("body"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := app.ScanImportFolder(folder); err == nil {
		t.Error("ScanImportFolder() accepted an unpicked folder")
	}
	if _, err := app.StartFolderImport(folder, "single"); err == nil {
		t.Error("StartFolderImport() accepted an unpicked folder")
	}
	if _, err := app.InspectPDFImport(file); err == nil {
		t.Error("InspectPDFImport() accepted an unpicked file")
	}
	if _, err := app.ImportFileToNotebook(file, ""); err == nil {
		t.Error("ImportFileToNotebook() accepted an unpicked file")
	}
	if _, err := app.ImportPDFToNotebook(file, ""); err == nil {
		t.Error("ImportPDFToNotebook() accepted an unpicked file")
	}
	shelf, err := app.ListNotebooks()
	if err != nil {
		t.Fatalf("ListNotebooks() error = %v", err)
	}
	if len(shelf) != 1 || shelf[0].NoteCount != 0 {
		t.Fatalf("a rejected call imported something: %+v", shelf)
	}
}

func TestAPickedFolderIsScannedThenImportedAsANotebook(t *testing.T) {
	app := newWorkspaceApp(t)
	vault := filepath.Join(t.TempDir(), "University")
	if err := os.MkdirAll(filepath.Join(vault, "Biology"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vault, "Biology", "Cells.md"), []byte("cells"), 0o600); err != nil {
		t.Fatal(err)
	}
	app.rememberPickedPath(vault)

	plan, err := app.ScanImportFolder(vault)
	if err != nil {
		t.Fatalf("ScanImportFolder() error = %v", err)
	}
	if plan.Notes != 1 || plan.Single.Name != "University" {
		t.Fatalf("plan = %+v", plan)
	}
	// Scanning keeps the picker approval, so the import that follows works.
	jobID, err := app.StartFolderImport(vault, "single")
	if err != nil {
		t.Fatalf("StartFolderImport() error = %v", err)
	}
	var outcome appinfra.FolderImportOutcome
	deadline := time.Now().Add(5 * time.Second)
	for {
		outcome, err = app.FolderImportResult(jobID)
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("FolderImportResult() error = %v", err)
	}
	if outcome.Status != appinfra.FolderImportDone || outcome.Imported != 1 {
		t.Fatalf("outcome = %+v", outcome)
	}
	// The approval is used up: the same path cannot be imported again unasked.
	if _, err := app.StartFolderImport(vault, "single"); err == nil {
		t.Fatal("StartFolderImport() reused a consumed approval")
	}
	shelf, _ := app.ListNotebooks()
	if shelf[0].Name != "University" || len(shelf[0].Sections) != 1 || shelf[0].Sections[0].Name != "Biology" {
		t.Fatalf("shelf = %+v", shelf)
	}
}

func TestNotebookMethodsForwardToTheService(t *testing.T) {
	app := newWorkspaceApp(t)

	created, err := app.CreateNotebook("Biology", "moss")
	if err != nil {
		t.Fatalf("CreateNotebook() error = %v", err)
	}
	if name, _ := app.AvailableNotebookName("Biology"); name != "Biology 2" {
		t.Fatalf("AvailableNotebookName() = %q, want Biology 2", name)
	}
	if err := app.CreateNotebookSection(created.Name, "Cells"); err != nil {
		t.Fatalf("CreateNotebookSection() error = %v", err)
	}
	note, err := app.CreateNoteInNotebook("Biology", "Cells", "Untitled", "")
	if err != nil {
		t.Fatalf("CreateNoteInNotebook() error = %v", err)
	}
	if err := app.SetNotebookFavorite("Biology", true); err != nil {
		t.Fatalf("SetNotebookFavorite() error = %v", err)
	}
	if err := app.SetNotebookColor("Biology", "slate"); err != nil {
		t.Fatalf("SetNotebookColor() error = %v", err)
	}
	renamed, err := app.RenameNotebook("Biology", "Life science")
	if err != nil {
		t.Fatalf("RenameNotebook() error = %v", err)
	}
	if !renamed.Favorite || renamed.Color != "slate" || renamed.NoteCount != 1 {
		t.Fatalf("renamed = %+v", renamed)
	}
	moved, err := app.MoveNoteToNotebook(note.ID, "", "")
	if err != nil {
		t.Fatalf("MoveNoteToNotebook() error = %v", err)
	}
	if notebook, _ := notebooks.Placement(moved.SourcePath); notebook != "" {
		t.Fatalf("note should be loose: %q", moved.SourcePath)
	}
	batch, err := app.MoveNotesToNotebook([]int64{note.ID}, "Life science", "Cells")
	if err != nil {
		t.Fatalf("MoveNotesToNotebook() error = %v", err)
	}
	if _, err := app.UndoMoveNotes(batch); err != nil {
		t.Fatalf("UndoMoveNotes() error = %v", err)
	}
	if _, err := app.TrashNotebook("Life science"); err != nil {
		t.Fatalf("TrashNotebook() error = %v", err)
	}
	if _, err := app.ExportNotebook("Ghost"); err == nil {
		t.Fatal("ExportNotebook(missing) error = nil")
	}
}
