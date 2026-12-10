package main

import (
	"fmt"

	appinfra "logbook/internal/app"
	"logbook/internal/ingest"
	"logbook/internal/notebooks"
	"logbook/internal/notes"
	"logbook/internal/platform"
)

// Notebooks: a notebook is a folder of the workspace's Markdown folder.

func (a *App) ListNotebooks() ([]notebooks.Notebook, error) {
	return a.notebooks.List()
}

func (a *App) CreateNotebook(name string, color string) (notebooks.Notebook, error) {
	return a.notebooks.Create(name, color)
}

// AvailableNotebookName returns the name a new notebook would really get:
// the same name, or a numbered one when it is taken.
func (a *App) AvailableNotebookName(name string) (string, error) {
	return a.notebooks.AvailableName(name)
}

func (a *App) RenameNotebook(name string, newName string) (notebooks.Notebook, error) {
	return a.notebooks.Rename(name, newName)
}

func (a *App) SetNotebookColor(name string, color string) error {
	return a.notebooks.SetColor(name, color)
}

func (a *App) SetNotebookFavorite(name string, favorite bool) error {
	return a.notebooks.SetFavorite(name, favorite)
}

// SetNotebookInReview puts a notebook, or Loose notes (the empty name), in or
// out of the flashcard review.
func (a *App) SetNotebookInReview(name string, inReview bool) error {
	return a.notebooks.SetInReview(name, inReview)
}

func (a *App) CreateNotebookSection(notebook string, section string) error {
	return a.notebooks.CreateSection(notebook, section)
}

func (a *App) MoveNoteToNotebook(noteID int64, notebook string, section string) (notes.Note, error) {
	return a.notebooks.MoveNote(noteID, notebook, section)
}

// MoveNotesToNotebook moves a selection of notes as one action. The batch it
// returns undoes the move when passed to UndoMoveNotes.
func (a *App) MoveNotesToNotebook(noteIDs []int64, notebook string, section string) (notebooks.MoveBatch, error) {
	return a.notebooks.MoveNotes(noteIDs, notebook, section)
}

// UndoMoveNotes puts each note of a move back where it was, or in Loose notes
// when that notebook or section is gone.
func (a *App) UndoMoveNotes(batch notebooks.MoveBatch) (notebooks.MoveBatch, error) {
	return a.notebooks.UndoMove(batch)
}

func (a *App) CreateNoteInNotebook(notebook string, section string, title string, bodyMarkdown string) (notes.Note, error) {
	return a.notebooks.CreateNote(notebook, section, title, bodyMarkdown)
}

// NotebookExport says where a notebook was exported and how many notes. It is
// declared here because the bindings cannot name a type of package export.
type NotebookExport struct {
	Folder string `json:"folder"`
	Notes  int    `json:"notes"`
}

// ExportNotebook asks for a destination folder and copies the notebook there
// with its sections as subfolders. An empty Folder means the picker was
// cancelled.
func (a *App) ExportNotebook(name string) (NotebookExport, error) {
	shelf, err := a.notebooks.List()
	if err != nil {
		return NotebookExport{}, err
	}
	for _, notebook := range shelf {
		if notebook.Name != name {
			continue
		}
		destination, err := platform.PickNotebookExportFolder(a.ctx)
		if err != nil || destination == "" {
			return NotebookExport{}, err
		}
		noteIDs := append([]int64{}, notebook.NoteIDs...)
		for _, section := range notebook.Sections {
			noteIDs = append(noteIDs, section.NoteIDs...)
		}
		exported, err := a.export.ExportNotebook(name, noteIDs, destination)
		return NotebookExport{Folder: exported.Folder, Notes: exported.Notes}, err
	}
	return NotebookExport{}, fmt.Errorf("%w: %q", notebooks.ErrNotFound, name)
}

// Import dialog: every path below was returned by a native picker.

// ScanImportFolder counts the notes of a picked folder and names the
// notebooks an import would create. It keeps the approval for the import.
func (a *App) ScanImportFolder(path string) (ingest.DirectoryPlan, error) {
	if err := a.picked.Lookup(path, false); err != nil {
		return ingest.DirectoryPlan{}, err
	}
	if err := a.ensureWorkspaceForImport(); err != nil {
		return ingest.DirectoryPlan{}, err
	}
	return a.ingest.ScanDirectory(path)
}

// StartFolderImport imports a picked folder in the background as notebooks.
// mode is "single" or "per-folder".
func (a *App) StartFolderImport(path string, mode string) (string, error) {
	if err := a.requirePickedPath(path); err != nil {
		return "", err
	}
	if err := a.ensureWorkspaceForImport(); err != nil {
		return "", err
	}
	return a.folderImports.Start(path, mode)
}

func (a *App) FolderImportResult(jobID string) (appinfra.FolderImportOutcome, error) {
	return a.folderImports.Result(jobID)
}

// InspectPDFImport counts the pages of a picked PDF that have text.
func (a *App) InspectPDFImport(path string) (ingest.PDFInfo, error) {
	if err := a.picked.Lookup(path, false); err != nil {
		return ingest.PDFInfo{}, err
	}
	return ingest.InspectPDF(path)
}

// ImportFileToNotebook imports a picked text or Markdown file as a note in
// notebook; the empty name is Loose notes.
func (a *App) ImportFileToNotebook(path string, notebook string) (notes.Note, error) {
	if err := a.requirePickedPath(path); err != nil {
		return notes.Note{}, err
	}
	if err := a.ensureWorkspaceForImport(); err != nil {
		return notes.Note{}, err
	}
	return a.ingest.ImportFileInto(path, notebook)
}

// ImportPDFToNotebook imports a picked PDF's text as a note in notebook.
func (a *App) ImportPDFToNotebook(path string, notebook string) (notes.Note, error) {
	if err := a.requirePickedPath(path); err != nil {
		return notes.Note{}, err
	}
	if err := a.ensureWorkspaceForImport(); err != nil {
		return notes.Note{}, err
	}
	return a.ingest.ImportPDFInto(path, notebook)
}
