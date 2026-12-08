package notes

import (
	"os"
	"path"
	"path/filepath"
	"testing"

	"logbook/internal/testing/dbtest"
)

func newFolderService(t *testing.T) (*Service, string) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	return NewService(staticWorkspaceProvider{workspace: fixture.Workspace}), fixture.FilesDir
}

func TestCreateInWritesTheNoteInsideTheFolder(t *testing.T) {
	service, filesDir := newFolderService(t)

	note, err := service.CreateIn("Cell respiration", "ATP", "Biology/Cells")
	if err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}
	if filepath.ToSlash(filepath.Dir(note.SourcePath)) != "Biology/Cells" {
		t.Fatalf("SourcePath = %q, want a file in Biology/Cells", note.SourcePath)
	}
	if _, err := os.Stat(filepath.Join(filesDir, filepath.FromSlash(note.SourcePath))); err != nil {
		t.Fatalf("note file missing: %v", err)
	}
}

func TestCreateInRejectsUnsafeFolders(t *testing.T) {
	service, filesDir := newFolderService(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(filesDir, "Escape")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	for _, dir := range []string{"../outside", "/abs", "Biology/../..", ".logbook/trash", "Escape", "Biology//Cells"} {
		if _, err := service.CreateIn("Note", "body", dir); err == nil {
			t.Errorf("CreateIn(%q) error = nil, want rejection", dir)
		}
	}
	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("a note was written outside the workspace: %v", entries)
	}
}

func TestMoveToFolderMovesTheFileAndKeepsTheBody(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, err := service.Create("Mitochondria", "The powerhouse.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	oldPath := filepath.Join(filesDir, note.SourcePath)

	moved, err := service.MoveToFolder(note.ID, "Biology/Cells")
	if err != nil {
		t.Fatalf("MoveToFolder() error = %v", err)
	}
	if moved.SourcePath != "Biology/Cells/"+filepath.Base(note.SourcePath) {
		t.Fatalf("SourcePath = %q", moved.SourcePath)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("old file still exists (err = %v)", err)
	}
	reloaded, err := service.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if reloaded.BodyMarkdown != "The powerhouse." || reloaded.FileStatus != FileOK {
		t.Fatalf("reloaded = %+v", reloaded)
	}

	back, err := service.MoveToFolder(note.ID, "")
	if err != nil {
		t.Fatalf("MoveToFolder(root) error = %v", err)
	}
	if back.SourcePath != filepath.Base(note.SourcePath) {
		t.Fatalf("SourcePath after moving back = %q", back.SourcePath)
	}
}

func TestMoveToFolderNeverOverwritesAnExistingFile(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, err := service.Create("Plan", "mine")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Join(filesDir, "Biology"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	occupied := filepath.Join(filesDir, "Biology", filepath.Base(note.SourcePath))
	if err := os.WriteFile(occupied, []byte("someone else's"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	moved, err := service.MoveToFolder(note.ID, "Biology")
	if err != nil {
		t.Fatalf("MoveToFolder() error = %v", err)
	}
	if moved.SourcePath == "Biology/"+filepath.Base(note.SourcePath) {
		t.Fatalf("the note took the occupied path %q", moved.SourcePath)
	}
	body, err := os.ReadFile(occupied)
	if err != nil || string(body) != "someone else's" {
		t.Fatalf("existing file changed: %q, %v", body, err)
	}
}

func TestMoveToFolderRejectsUnsafeDestinations(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, err := service.Create("Plan", "mine")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	for _, dir := range []string{"..", "../x", ".logbook", "/tmp"} {
		if _, err := service.MoveToFolder(note.ID, dir); err == nil {
			t.Errorf("MoveToFolder(%q) error = nil, want rejection", dir)
		}
	}
	if _, err := os.Stat(filepath.Join(filesDir, note.SourcePath)); err != nil {
		t.Fatalf("note file moved by a rejected call: %v", err)
	}
}

func TestRenameFolderRewritesTheNotePaths(t *testing.T) {
	service, filesDir := newFolderService(t)
	inside, err := service.CreateIn("Cells", "a", "Bio/Cells")
	if err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}
	sibling, err := service.CreateIn("Other", "b", "Biology")
	if err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}

	if err := service.RenameFolder("Bio", "Life science"); err != nil {
		t.Fatalf("RenameFolder() error = %v", err)
	}
	renamed, err := service.Get(inside.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if renamed.SourcePath != "Life science/Cells/"+filepath.Base(inside.SourcePath) || renamed.BodyMarkdown != "a" || renamed.FileStatus != FileOK {
		t.Fatalf("renamed = %+v", renamed)
	}
	untouched, err := service.Get(sibling.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if untouched.SourcePath != sibling.SourcePath {
		t.Fatalf("a note in the sibling folder Biology was rewritten: %q", untouched.SourcePath)
	}
	if _, err := os.Stat(filepath.Join(filesDir, "Bio")); !os.IsNotExist(err) {
		t.Fatalf("old folder still exists (err = %v)", err)
	}
}

func TestRenameFolderRefusesAnExistingDestination(t *testing.T) {
	service, filesDir := newFolderService(t)
	if _, err := service.CreateIn("A", "a", "Bio"); err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Join(filesDir, "History"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := service.RenameFolder("Bio", "History"); err == nil {
		t.Fatal("RenameFolder() error = nil, want refusal")
	}
	if _, err := os.Stat(filepath.Join(filesDir, "Bio")); err != nil {
		t.Fatalf("source folder changed: %v", err)
	}
}

func TestRemoveEmptyFolderKeepsFoldersThatStillHoldFiles(t *testing.T) {
	service, filesDir := newFolderService(t)
	if err := os.MkdirAll(filepath.Join(filesDir, "Empty", "Section"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Join(filesDir, "Busy", "Section"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	keep := filepath.Join(filesDir, "Busy", "Section", "drawing.png")
	if err := os.WriteFile(keep, []byte("png"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	removed, err := service.RemoveEmptyFolder("Empty")
	if err != nil || !removed {
		t.Fatalf("RemoveEmptyFolder(Empty) = %v, %v; want removed", removed, err)
	}
	removed, err = service.RemoveEmptyFolder("Busy")
	if err != nil || removed {
		t.Fatalf("RemoveEmptyFolder(Busy) = %v, %v; want kept", removed, err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("user file was deleted: %v", err)
	}
}

func TestFreePathSkipsFilesOnDiskAndIndexedPaths(t *testing.T) {
	service, filesDir := newFolderService(t)
	if err := os.WriteFile(filepath.Join(filesDir, "Reading list.md"), []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	free, err := service.FreePath("Reading list.md")
	if err != nil {
		t.Fatalf("FreePath() error = %v", err)
	}
	if free != "Reading list 2.md" {
		t.Fatalf("FreePath() = %q, want %q", free, "Reading list 2.md")
	}
}

func TestMoveToFolderNeverOverwritesAFileThatAppearsAtTheDestination(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, err := service.CreateIn("Krebs cycle", "Citrate.", "Biology")
	if err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}
	if err := os.MkdirAll(filepath.Join(filesDir, "Chemistry"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	raced := filepath.Join(filesDir, "Chemistry", path.Base(note.SourcePath))
	real := renameNoReplace
	renameNoReplace = func(from string, to string) error {
		// A sync program writes the destination after the free-name check.
		if to == raced {
			if err := os.WriteFile(raced, []byte("Synced elsewhere."), 0o600); err != nil {
				t.Fatalf("WriteFile() error = %v", err)
			}
		}
		return real(from, to)
	}
	t.Cleanup(func() { renameNoReplace = real })

	moved, err := service.MoveToFolder(note.ID, "Chemistry")
	if err != nil {
		t.Fatalf("MoveToFolder() error = %v", err)
	}
	if body, err := os.ReadFile(raced); err != nil || string(body) != "Synced elsewhere." {
		t.Fatalf("the other file was replaced: %q, %v", body, err)
	}
	if moved.SourcePath == "Chemistry/"+path.Base(note.SourcePath) || path.Dir(moved.SourcePath) != "Chemistry" {
		t.Fatalf("moved path = %q, want a numbered name in Chemistry", moved.SourcePath)
	}
	if body, err := os.ReadFile(filepath.Join(filesDir, filepath.FromSlash(moved.SourcePath))); err != nil || string(body) != "Citrate." {
		t.Fatalf("moved note file = %q, %v", body, err)
	}
}
