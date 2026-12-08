package notes

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

var trashTime = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func listedIDs(t *testing.T, service *Service) map[int64]bool {
	t.Helper()
	summaries, err := service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	ids := map[int64]bool{}
	for _, summary := range summaries {
		ids[summary.ID] = true
	}
	return ids
}

func TestTrashNoteMovesTheFileIntoTheTrashAndHidesTheNote(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, err := service.CreateIn("Krebs cycle", "Citrate.", "Biology/Cells")
	if err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}

	item, err := service.TrashNote(note.ID, trashTime)
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}
	if item.Kind != TrashKindNote || item.Name != "Krebs cycle" || item.OriginalFolder != "Biology/Cells" || item.NoteCount != 1 {
		t.Fatalf("item = %+v", item)
	}
	if _, err := os.Stat(filepath.Join(filesDir, filepath.FromSlash(note.SourcePath))); !os.IsNotExist(err) {
		t.Fatalf("the note file is still in its notebook: %v", err)
	}
	trashed, err := service.Get(note.ID)
	if err != nil {
		t.Fatalf("Get(trashed) error = %v", err)
	}
	if !strings.HasPrefix(trashed.SourcePath, TrashFolder+"/") || trashed.BodyMarkdown != "Citrate." || trashed.FileStatus != FileOK {
		t.Fatalf("trashed note = %+v, want its file kept under %s", trashed, TrashFolder)
	}
	if listedIDs(t, service)[note.ID] {
		t.Fatal("List() still shows the trashed note")
	}
	paths, err := service.Paths()
	if err != nil {
		t.Fatalf("Paths() error = %v", err)
	}
	for _, notePath := range paths {
		if notePath.ID == note.ID {
			t.Fatal("Paths() still places the trashed note on the shelf")
		}
	}
	if _, err := service.TrashNote(note.ID, trashTime); !errors.Is(err, ErrInTrash) {
		t.Fatalf("TrashNote(again) error = %v, want ErrInTrash", err)
	}
}

func TestRestoreNoteGoesBackToItsFolderOrToLooseNotes(t *testing.T) {
	service, filesDir := newFolderService(t)
	inSection, _ := service.CreateIn("Krebs cycle", "Citrate.", "Biology/Cells")
	gone, _ := service.CreateIn("Photosynthesis", "Light.", "Botany")

	first, err := service.TrashNote(inSection.ID, trashTime)
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}
	second, err := service.TrashNote(gone.ID, trashTime)
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}
	// The Botany folder disappears while its note is in the trash.
	if err := os.Remove(filepath.Join(filesDir, "Botany")); err != nil {
		t.Fatalf("remove Botany: %v", err)
	}

	restored, err := service.RestoreNote(first.ID)
	if err != nil {
		t.Fatalf("RestoreNote() error = %v", err)
	}
	if path.Dir(restored.SourcePath) != "Biology/Cells" || restored.BodyMarkdown != "Citrate." {
		t.Fatalf("restored = %+v, want it back in Biology/Cells", restored)
	}
	loose, err := service.RestoreNote(second.ID)
	if err != nil {
		t.Fatalf("RestoreNote(folder gone) error = %v", err)
	}
	if path.Dir(loose.SourcePath) != "." {
		t.Fatalf("restored = %q, want a loose note", loose.SourcePath)
	}
	if _, err := os.Stat(filepath.Join(filesDir, "Botany")); !os.IsNotExist(err) {
		t.Fatalf("restore recreated a folder that was gone: %v", err)
	}
	ids := listedIDs(t, service)
	if !ids[inSection.ID] || !ids[gone.ID] {
		t.Fatalf("List() = %v, want both notes back", ids)
	}
	items, err := service.TrashItems()
	if err != nil || len(items) != 0 {
		t.Fatalf("TrashItems() = %+v, %v, want an empty trash", items, err)
	}
	entries, _ := os.ReadDir(filepath.Join(filesDir, TrashFolder))
	if len(entries) != 0 {
		t.Fatalf("the trash folder kept %v after the restore", entries)
	}
}

func TestRestoreNeverReplacesAFileWithTheSameName(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, _ := service.CreateIn("Krebs cycle", "Citrate.", "Biology")
	item, err := service.TrashNote(note.ID, trashTime)
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}
	occupied := filepath.Join(filesDir, filepath.FromSlash(note.SourcePath))
	if err := os.WriteFile(occupied, []byte("someone else"), 0o600); err != nil {
		t.Fatal(err)
	}

	restored, err := service.RestoreNote(item.ID)
	if err != nil {
		t.Fatalf("RestoreNote() error = %v", err)
	}
	if restored.SourcePath == note.SourcePath {
		t.Fatal("restore took the name of an existing file")
	}
	if body, _ := os.ReadFile(occupied); string(body) != "someone else" {
		t.Fatalf("existing file was replaced: %q", body)
	}
}

func TestTrashFolderKeepsEveryFileAndRestoresUnderANewName(t *testing.T) {
	service, filesDir := newFolderService(t)
	top, _ := service.CreateIn("Cells", "Membranes.", "Biology")
	deep, _ := service.CreateIn("Krebs", "Citrate.", "Biology/Metabolism")
	other, _ := service.CreateIn("Optics", "Lenses.", "Physics")
	if err := os.WriteFile(filepath.Join(filesDir, "Biology", "diagram.png"), []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}

	item, err := service.TrashFolder("Biology", "Biology", `{"color":"moss"}`, trashTime)
	if err != nil {
		t.Fatalf("TrashFolder() error = %v", err)
	}
	if item.Kind != TrashKindNotebook || item.NoteCount != 2 || item.Metadata != `{"color":"moss"}` {
		t.Fatalf("item = %+v", item)
	}
	if _, err := os.Stat(filepath.Join(filesDir, "Biology")); !os.IsNotExist(err) {
		t.Fatalf("the notebook folder is still on the shelf: %v", err)
	}
	ids := listedIDs(t, service)
	if ids[top.ID] || ids[deep.ID] || !ids[other.ID] {
		t.Fatalf("List() = %v, want only the Physics note", ids)
	}

	// A new notebook takes the name while the old one is in the trash.
	if err := os.Mkdir(filepath.Join(filesDir, "Biology"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := service.RestoreFolder(item.ID, "Biology"); !errors.Is(err, ErrFolderExists) {
		t.Fatalf("RestoreFolder(taken) error = %v, want ErrFolderExists", err)
	}
	if err := service.RestoreFolder(item.ID, "Biology 2"); err != nil {
		t.Fatalf("RestoreFolder() error = %v", err)
	}
	restoredDeep, err := service.Get(deep.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if restoredDeep.SourcePath != "Biology 2/Metabolism/"+path.Base(deep.SourcePath) || restoredDeep.BodyMarkdown != "Citrate." {
		t.Fatalf("restored note = %+v", restoredDeep)
	}
	if _, err := os.Stat(filepath.Join(filesDir, "Biology 2", "diagram.png")); err != nil {
		t.Fatalf("a file that is not a note was lost: %v", err)
	}
	if ids := listedIDs(t, service); !ids[top.ID] || !ids[deep.ID] {
		t.Fatalf("List() = %v, want the notebook's notes back", ids)
	}
}

func TestTrashFolderRejectsUnsafeFolders(t *testing.T) {
	service, filesDir := newFolderService(t)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(filesDir, "Escape")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	for _, folder := range []string{"", "../outside", ".logbook", TrashFolder, "Escape", "Missing"} {
		if _, err := service.TrashFolder(folder, folder, "", trashTime); err == nil {
			t.Errorf("TrashFolder(%q) error = nil, want rejection", folder)
		}
	}
}

func TestDeleteTrashItemRemovesTheNotesAndFilesForGood(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, _ := service.CreateIn("Cells", "Membranes.", "Biology")
	kept, _ := service.CreateIn("Optics", "Lenses.", "Physics")
	item, err := service.TrashFolder("Biology", "Biology", "", trashTime)
	if err != nil {
		t.Fatalf("TrashFolder() error = %v", err)
	}

	if err := service.DeleteTrashItem(item.ID); err != nil {
		t.Fatalf("DeleteTrashItem() error = %v", err)
	}
	if _, err := service.Get(note.ID); err == nil {
		t.Fatal("the note still exists after Delete forever")
	}
	if _, err := os.Stat(filepath.Join(filesDir, TrashFolder, "1")); !os.IsNotExist(err) {
		t.Fatalf("the trashed files are still on disk: %v", err)
	}
	if _, err := service.Get(kept.ID); err != nil {
		t.Fatalf("a note outside the trash was touched: %v", err)
	}
	if err := service.DeleteTrashItem(item.ID); !errors.Is(err, ErrTrashItemNotFound) {
		t.Fatalf("DeleteTrashItem(again) error = %v, want ErrTrashItemNotFound", err)
	}
}

func TestDeleteTrashItemDoesNotFollowASymlinkOutOfTheTrash(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, _ := service.CreateIn("Cells", "Membranes.", "")
	item, err := service.TrashNote(note.ID, trashTime)
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}
	outside := t.TempDir()
	keep := filepath.Join(outside, "keep.md")
	if err := os.WriteFile(keep, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	itemDir := filepath.Join(filesDir, TrashFolder, "1")
	if err := os.Symlink(outside, filepath.Join(itemDir, "link")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	if err := service.DeleteTrashItem(item.ID); err != nil {
		t.Fatalf("DeleteTrashItem() error = %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("a file outside the workspace was deleted: %v", err)
	}
}

func TestTrashItemsListsOldestLastWithTheirNotes(t *testing.T) {
	service, _ := newFolderService(t)
	first, _ := service.Create("First", "a")
	second, _ := service.Create("Second", "b")
	if _, err := service.TrashNote(first.ID, trashTime); err != nil {
		t.Fatal(err)
	}
	if _, err := service.TrashNote(second.ID, trashTime.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	items, err := service.TrashItems()
	if err != nil {
		t.Fatalf("TrashItems() error = %v", err)
	}
	if len(items) != 2 || items[0].Name != "Second" || items[1].Name != "First" {
		t.Fatalf("TrashItems() = %+v, want newest first", items)
	}
	if len(items[1].NoteIDs) != 1 || items[1].NoteIDs[0] != first.ID {
		t.Fatalf("NoteIDs = %v", items[1].NoteIDs)
	}
	if items[1].TrashedAt != trashTime.Format(time.RFC3339Nano) {
		t.Fatalf("TrashedAt = %q", items[1].TrashedAt)
	}
}

func TestATrashedNoteCannotBeMoved(t *testing.T) {
	service, _ := newFolderService(t)
	note, _ := service.Create("Cells", "Membranes.")
	if _, err := service.TrashNote(note.ID, trashTime); err != nil {
		t.Fatal(err)
	}
	if _, err := service.MoveToFolder(note.ID, "Biology"); !errors.Is(err, ErrInTrash) {
		t.Fatalf("MoveToFolder(trashed) error = %v, want ErrInTrash", err)
	}
}

// leaveInterruptedTrashFolder fakes a trash run that crashed after it moved a
// file into .trash/<id> but before the database committed, so the id is free
// again while its folder still exists.
func leaveInterruptedTrashFolder(t *testing.T, filesDir string, itemID int64) string {
	t.Helper()
	leftover := filepath.Join(filesDir, TrashFolder, strconv.FormatInt(itemID, 10))
	if err := os.MkdirAll(leftover, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(leftover, "Moved before the crash.md"), []byte("Kept."), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return leftover
}

// assertInterruptedFileKept checks the file of the interrupted run is still
// in the trash folder, in some subfolder other than the new item's.
func assertInterruptedFileKept(t *testing.T, filesDir string, itemID int64) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(filesDir, TrashFolder, "*", "Moved before the crash.md"))
	if err != nil {
		t.Fatalf("Glob() error = %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("interrupted file copies = %v, want exactly one kept", matches)
	}
	if filepath.Base(filepath.Dir(matches[0])) == strconv.FormatInt(itemID, 10) {
		t.Fatalf("interrupted file %s was left inside the new item's folder", matches[0])
	}
	body, err := os.ReadFile(matches[0])
	if err != nil || string(body) != "Kept." {
		t.Fatalf("interrupted file = %q, %v", body, err)
	}
}

func TestTrashNoteSetsAsideAFolderLeftByAnInterruptedRun(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, err := service.CreateIn("Krebs cycle", "Citrate.", "Biology")
	if err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}
	leaveInterruptedTrashFolder(t, filesDir, 1)

	item, err := service.TrashNote(note.ID, trashTime)
	if err != nil {
		t.Fatalf("TrashNote() error = %v, want a leftover folder never to block the trash", err)
	}
	if item.ID != 1 {
		t.Fatalf("item.ID = %d, want the reused id 1 for this test", item.ID)
	}
	trashed, err := service.Get(note.ID)
	if err != nil || trashed.FileStatus != FileOK || trashed.BodyMarkdown != "Citrate." {
		t.Fatalf("trashed note = %+v, %v", trashed, err)
	}
	assertInterruptedFileKept(t, filesDir, item.ID)
}

func TestTrashFolderSetsAsideAFolderLeftByAnInterruptedRun(t *testing.T) {
	service, filesDir := newFolderService(t)
	if _, err := service.CreateIn("Krebs cycle", "Citrate.", "Biology"); err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}
	leaveInterruptedTrashFolder(t, filesDir, 1)

	item, err := service.TrashFolder("Biology", "Biology", "", trashTime)
	if err != nil {
		t.Fatalf("TrashFolder() error = %v, want a leftover folder never to block the trash", err)
	}
	if item.ID != 1 || item.NoteCount != 1 {
		t.Fatalf("item = %+v", item)
	}
	if _, err := os.Stat(filepath.Join(filesDir, TrashFolder, "1", "Biology")); err != nil {
		t.Fatalf("trashed folder missing: %v", err)
	}
	assertInterruptedFileKept(t, filesDir, item.ID)
}

func TestATrashedNoteWithAMissingFileLetsGoOfItsLivePath(t *testing.T) {
	service, filesDir := newFolderService(t)
	note, err := service.CreateIn("Krebs cycle", "Citrate.", "Biology")
	if err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}
	livePath := filepath.Join(filesDir, filepath.FromSlash(note.SourcePath))
	if err := os.Remove(livePath); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	item, err := service.TrashNote(note.ID, trashTime)
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}

	// Another file now takes the note's old place in the notebook.
	if err := os.WriteFile(livePath, []byte("A different note."), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if _, err := service.ReconcileAll(); err != nil {
		t.Fatalf("ReconcileAll() error = %v", err)
	}
	trashed, err := service.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if trashed.BodyMarkdown != "Citrate." {
		t.Fatalf("trashed note body = %q, want its cached text kept", trashed.BodyMarkdown)
	}
	if !strings.HasPrefix(trashed.SourcePath, TrashFolder+"/") {
		t.Fatalf("trashed note path = %q, want it detached under %s", trashed.SourcePath, TrashFolder)
	}

	restored, err := service.RestoreNote(item.ID)
	if err != nil {
		t.Fatalf("RestoreNote() error = %v", err)
	}
	if restored.SourcePath == note.SourcePath || strings.HasPrefix(restored.SourcePath, TrashFolder+"/") {
		t.Fatalf("restored path = %q, want a free path outside the trash, not the occupied %q", restored.SourcePath, note.SourcePath)
	}
	if path.Dir(restored.SourcePath) != "Biology" {
		t.Fatalf("restored path = %q, want it back in Biology", restored.SourcePath)
	}
	if body, err := os.ReadFile(livePath); err != nil || string(body) != "A different note." {
		t.Fatalf("the other file changed: %q, %v", body, err)
	}
}

func TestDeleteTrashItemThatCannotRemoveItsFilesStaysInTheTrash(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions and a non-root user")
	}
	service, filesDir := newFolderService(t)
	note, err := service.CreateIn("Krebs cycle", "Citrate.", "Biology")
	if err != nil {
		t.Fatalf("CreateIn() error = %v", err)
	}
	item, err := service.TrashNote(note.ID, trashTime)
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}
	itemDir := filepath.Join(filesDir, TrashFolder, strconv.FormatInt(item.ID, 10))
	if err := os.Chmod(itemDir, 0o500); err != nil {
		t.Fatalf("Chmod() error = %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(itemDir, 0o700) })

	if err := service.DeleteTrashItem(item.ID); err == nil {
		t.Fatal("DeleteTrashItem() error = nil, want the file removal failure")
	}
	if _, err := service.TrashItem(item.ID); err != nil {
		t.Fatalf("TrashItem() error = %v, want the item kept so the deletion can be retried", err)
	}

	if err := os.Chmod(itemDir, 0o700); err != nil {
		t.Fatalf("Chmod() error = %v", err)
	}
	if err := service.DeleteTrashItem(item.ID); err != nil {
		t.Fatalf("DeleteTrashItem(retry) error = %v", err)
	}
	if _, err := service.TrashItem(item.ID); !errors.Is(err, ErrTrashItemNotFound) {
		t.Fatalf("TrashItem() error = %v, want ErrTrashItemNotFound", err)
	}
	if _, err := os.Lstat(itemDir); !os.IsNotExist(err) {
		t.Fatalf("trash item folder still there: %v", err)
	}
}
