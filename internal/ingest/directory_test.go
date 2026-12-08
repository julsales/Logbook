package ingest

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"logbook/internal/notebooks"
	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
)

type directoryFixture struct {
	service  *Service
	shelf    *notebooks.Service
	filesDir string
}

func newDirectoryFixture(t *testing.T) directoryFixture {
	t.Helper()
	ws := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: ws.Workspace}
	noteService := notes.NewService(provider)
	return directoryFixture{
		service:  NewService(noteService, provider),
		shelf:    notebooks.NewService(provider, noteService),
		filesDir: ws.FilesDir,
	}
}

// writeVault creates files under a new folder called name and returns it.
func writeVault(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), name)
	for relative, body := range files {
		full := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("MkdirAll() error = %v", err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	return root
}

func shelfNames(t *testing.T, shelf *notebooks.Service) []string {
	t.Helper()
	list, err := shelf.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	var names []string
	for _, notebook := range list {
		if !notebook.Loose {
			names = append(names, notebook.Name)
		}
	}
	return names
}

func TestImportDirectoryAsOneNotebookTurnsSubfoldersIntoSections(t *testing.T) {
	f := newDirectoryFixture(t)
	vault := writeVault(t, "University", map[string]string{
		"Plan.md":                "plan",
		"Biology/Cells.md":       "cells",
		"Biology/Deep/Krebs.md":  "krebs",
		"History/Revolution.md":  "revolution",
		".obsidian/workspace.md": "config",
	})

	result, err := f.service.ImportDirectoryAs(context.Background(), vault, OneNotebook, nil)
	if err != nil {
		t.Fatalf("ImportDirectoryAs() error = %v", err)
	}
	if result.Imported != 4 || result.Total != 4 || !slices.Equal(result.Notebooks, []string{"University"}) || result.LooseNotes != 0 {
		t.Fatalf("result = %+v", result)
	}
	list, _ := f.shelf.List()
	university := list[0]
	if university.Name != "University" || university.NoteCount != 4 || len(university.NoteIDs) != 1 {
		t.Fatalf("notebook = %+v", university)
	}
	var sections []string
	for _, section := range university.Sections {
		sections = append(sections, section.Name)
	}
	if !slices.Equal(sections, []string{"Biology", "History"}) {
		t.Fatalf("sections = %v, want Biology and History", sections)
	}
	if body, err := os.ReadFile(filepath.Join(f.filesDir, "University", "Biology", "Deep", "Krebs.md")); err != nil || string(body) != "krebs" {
		t.Fatalf("nested note not copied with its folders: %q, %v", body, err)
	}
	if body, err := os.ReadFile(filepath.Join(vault, "Plan.md")); err != nil || string(body) != "plan" {
		t.Fatalf("the original changed: %q, %v", body, err)
	}
}

func TestImportDirectoryAsNotebookPerFolderSendsTopNotesToLooseNotes(t *testing.T) {
	f := newDirectoryFixture(t)
	if err := os.WriteFile(filepath.Join(f.filesDir, "Plan.md"), []byte("already here"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	vault := writeVault(t, "University", map[string]string{
		"Plan.md":                  "plan",
		"Biology/Cells/Cells.md":   "cells",
		"History/Revolution.md":    "revolution",
		"History/Wars/Trenches.md": "trenches",
	})

	result, err := f.service.ImportDirectoryAs(context.Background(), vault, NotebookPerFolder, nil)
	if err != nil {
		t.Fatalf("ImportDirectoryAs() error = %v", err)
	}
	if result.Imported != 4 || result.LooseNotes != 1 || !slices.Equal(result.Notebooks, []string{"Biology", "History"}) {
		t.Fatalf("result = %+v", result)
	}
	if !slices.Equal(shelfNames(t, f.shelf), []string{"Biology", "History"}) {
		t.Fatalf("shelf = %v", shelfNames(t, f.shelf))
	}
	if body, _ := os.ReadFile(filepath.Join(f.filesDir, "Plan.md")); string(body) != "already here" {
		t.Fatalf("an existing file was overwritten: %q", body)
	}
	if body, _ := os.ReadFile(filepath.Join(f.filesDir, "Plan 2.md")); string(body) != "plan" {
		t.Fatalf("the loose note should be copied beside the existing file, got %q", body)
	}
	if _, err := os.Stat(filepath.Join(f.filesDir, "Biology", "Cells", "Cells.md")); err != nil {
		t.Fatalf("section note missing: %v", err)
	}
}

func TestImportingTheSameFolderAgainMakesANumberedNotebook(t *testing.T) {
	f := newDirectoryFixture(t)
	vault := writeVault(t, "Biology", map[string]string{"Cells.md": "cells"})

	for range 2 {
		if _, err := f.service.ImportDirectoryAs(context.Background(), vault, OneNotebook, nil); err != nil {
			t.Fatalf("ImportDirectoryAs() error = %v", err)
		}
	}
	if !slices.Equal(shelfNames(t, f.shelf), []string{"Biology", "Biology 2"}) {
		t.Fatalf("shelf = %v, want Biology and Biology 2", shelfNames(t, f.shelf))
	}
	plan, err := f.service.ScanDirectory(vault)
	if err != nil {
		t.Fatalf("ScanDirectory() error = %v", err)
	}
	if plan.Single.Name != "Biology 3" {
		t.Fatalf("plan.Single = %+v, want the next free name", plan.Single)
	}
}

func TestScanDirectoryCountsNotesFoldersAndPlannedNames(t *testing.T) {
	f := newDirectoryFixture(t)
	if _, err := f.shelf.Create("History", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	vault := writeVault(t, "University", map[string]string{
		"Plan.md":               "plan",
		"Biology/Cells.md":      "cells",
		"Biology/Deep/Krebs.md": "krebs",
		"History/Revolution.md": "revolution",
		"Photos/cat.png":        "png",
	})

	plan, err := f.service.ScanDirectory(vault)
	if err != nil {
		t.Fatalf("ScanDirectory() error = %v", err)
	}
	if plan.Name != "University" || plan.Notes != 4 || plan.Folders != 3 || plan.LooseNotes != 1 {
		t.Fatalf("plan = %+v", plan)
	}
	if plan.Single != (PlannedNotebook{Folder: "University", Name: "University"}) {
		t.Fatalf("plan.Single = %+v", plan.Single)
	}
	want := []PlannedNotebook{{Folder: "Biology", Name: "Biology"}, {Folder: "History", Name: "History 2"}}
	if !slices.Equal(plan.PerFolder, want) {
		t.Fatalf("plan.PerFolder = %+v, want %+v", plan.PerFolder, want)
	}
	if len(shelfNames(t, f.shelf)) != 1 {
		t.Fatal("scanning must not create notebooks")
	}

	empty, err := f.service.ScanDirectory(writeVault(t, "Photos", map[string]string{"cat.png": "png"}))
	if err != nil {
		t.Fatalf("ScanDirectory(empty) error = %v", err)
	}
	if empty.Notes != 0 || empty.Name != "Photos" {
		t.Fatalf("empty plan = %+v", empty)
	}
}

func TestImportDirectoryAsReportsSkippedFilesAndKeepsGoing(t *testing.T) {
	f := newDirectoryFixture(t)
	vault := writeVault(t, "Mixed", map[string]string{
		"Good.md":        "good",
		"Drawing.canvas": "{}",
	})
	huge, err := os.Create(filepath.Join(vault, "Broken.md"))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := huge.Truncate(notes.MaxMarkdownFileBytes + 1); err != nil {
		t.Fatalf("Truncate() error = %v", err)
	}
	huge.Close()

	result, err := f.service.ImportDirectoryAs(context.Background(), vault, OneNotebook, nil)
	if err != nil {
		t.Fatalf("ImportDirectoryAs() error = %v", err)
	}
	if result.Imported != 1 || result.Total != 2 || result.SkippedCount != 2 {
		t.Fatalf("result = %+v", result)
	}
	reasons := map[string]string{}
	for _, skipped := range result.Skipped {
		reasons[skipped.Path] = skipped.Reason
	}
	if reasons["Broken.md"] != SkippedUnreadable || reasons["Drawing.canvas"] != SkippedNotANote {
		t.Fatalf("skipped = %+v", result.Skipped)
	}
}

func TestStoppingAnImportKeepsTheNotesAlreadyImported(t *testing.T) {
	f := newDirectoryFixture(t)
	vault := writeVault(t, "Biology", map[string]string{"A.md": "a", "B.md": "b", "C.md": "c"})
	ctx, cancel := context.WithCancel(context.Background())

	result, err := f.service.ImportDirectoryAs(ctx, vault, OneNotebook, func(progress Progress) {
		if progress.Current == 2 {
			cancel()
		}
	})
	if err == nil || ctx.Err() == nil {
		t.Fatalf("ImportDirectoryAs() error = %v, want cancellation", err)
	}
	if result.Imported != 2 || result.Total != 3 {
		t.Fatalf("result = %+v, want 2 of 3 imported", result)
	}
	list, _ := f.shelf.List()
	if list[0].Name != "Biology" || list[0].NoteCount != 2 {
		t.Fatalf("the notes imported before the stop should stay: %+v", list[0])
	}
}

func TestImportDirectoryAsUsesASafeNameForAnOddFolder(t *testing.T) {
	f := newDirectoryFixture(t)
	vault := writeVault(t, "imports", map[string]string{"A.md": "a", "CON/B.md": "b"})

	result, err := f.service.ImportDirectoryAs(context.Background(), vault, NotebookPerFolder, nil)
	if err != nil {
		t.Fatalf("ImportDirectoryAs() error = %v", err)
	}
	if result.Imported != 2 || len(result.Notebooks) != 1 || result.Notebooks[0] != fallbackNotebookName {
		t.Fatalf("result = %+v", result)
	}
	if strings.Contains(strings.Join(shelfNames(t, f.shelf), ","), "CON") {
		t.Fatalf("a reserved folder name reached the shelf: %v", shelfNames(t, f.shelf))
	}
}

func TestImportFileIntoPutsTheNoteInTheNotebook(t *testing.T) {
	f := newDirectoryFixture(t)
	if _, err := f.shelf.Create("Biology", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	source := filepath.Join(t.TempDir(), "mitochondria.md")
	if err := os.WriteFile(source, []byte("ATP"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	note, err := f.service.ImportFileInto(source, "Biology")
	if err != nil {
		t.Fatalf("ImportFileInto() error = %v", err)
	}
	if notebook, _ := notebooks.Placement(note.SourcePath); notebook != "Biology" {
		t.Fatalf("SourcePath = %q, want a file in Biology", note.SourcePath)
	}
	if _, err := f.service.ImportFileInto(source, "Ghost"); err == nil {
		t.Fatal("ImportFileInto(missing notebook) error = nil")
	}
	list, _ := f.shelf.List()
	if list[len(list)-1].NoteCount != 0 {
		t.Fatalf("a rejected import left a loose note behind: %+v", list[len(list)-1])
	}
}

func TestImportDirectoryRefusesAPickedFolderThatIsASymlinkInsteadOfImportingNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks needs extra privileges on Windows")
	}
	f := newDirectoryFixture(t)
	real := writeVault(t, "Real university", map[string]string{
		"Plan.md":          "plan",
		"Biology/Cells.md": "cells",
	})
	picked := filepath.Join(t.TempDir(), "University")
	if err := os.Symlink(real, picked); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	if plan, err := f.service.ScanDirectory(picked); err == nil {
		t.Fatalf("ScanDirectory() = %+v, want the symlinked folder refused with an error", plan)
	}
	result, err := f.service.ImportDirectoryAs(context.Background(), picked, OneNotebook, nil)
	if err == nil {
		t.Fatalf("ImportDirectoryAs() = %+v, want the symlinked folder refused with an error", result)
	}
	if result.Imported != 0 || len(shelfNames(t, f.shelf)) != 0 {
		t.Fatalf("result = %+v, shelf = %v, want nothing created", result, shelfNames(t, f.shelf))
	}
}
