package trash

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"logbook/internal/notebooks"
	"logbook/internal/notes"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspaceProvider struct {
	workspace *workspace.Workspace
}

func (p staticWorkspaceProvider) Current() (*workspace.Workspace, error) {
	return p.workspace, nil
}

type fixture struct {
	trash     *Service
	notes     *notes.Service
	notebooks *notebooks.Service
	filesDir  string
	now       time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ws := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: ws.Workspace}
	noteService := notes.NewService(provider)
	shelf := notebooks.NewService(provider, noteService)
	f := &fixture{notes: noteService, notebooks: shelf, filesDir: ws.FilesDir, now: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	f.trash = NewService(noteService, shelf)
	f.trash.now = func() time.Time { return f.now }
	return f
}

func onShelf(t *testing.T, f *fixture) map[int64]bool {
	t.Helper()
	summaries, err := f.notes.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	ids := map[int64]bool{}
	for _, summary := range summaries {
		ids[summary.ID] = true
	}
	return ids
}

func TestTrashNotesIsOneUndoableAction(t *testing.T) {
	f := newFixture(t)
	if _, err := f.notebooks.Create("Biology", "moss"); err != nil {
		t.Fatal(err)
	}
	one, _ := f.notes.CreateIn("Cells", "a", "Biology/Cells")
	two, _ := f.notes.Create("Loose", "b")

	batch, err := f.trash.TrashNotes([]int64{one.ID, two.ID})
	if err != nil {
		t.Fatalf("TrashNotes() error = %v", err)
	}
	if len(batch.Items) != 2 {
		t.Fatalf("TrashNotes() = %+v, want two items", batch)
	}
	first := batch.Items[0]
	if first.Kind != KindNote || first.Name != "Cells" || first.Notebook != "Biology" || first.Section != "Cells" || first.NoteCount != 1 {
		t.Fatalf("item = %+v", first)
	}
	if first.TrashedAt != "2026-12-01T09:00:00Z" || first.PurgeAt != "2026-12-31T09:00:00Z" {
		t.Fatalf("dates = %q / %q, want deleted now and gone in 30 days", first.TrashedAt, first.PurgeAt)
	}
	if ids := onShelf(t, f); ids[one.ID] || ids[two.ID] {
		t.Fatalf("trashed notes still listed: %v", ids)
	}

	restored, err := f.trash.Restore(batch.ItemIDs())
	if err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	if len(restored) != 2 || restored[0].Notebook != "Biology" || restored[0].Section != "Cells" || restored[1].Notebook != "" {
		t.Fatalf("Restore() = %+v", restored)
	}
	if ids := onShelf(t, f); !ids[one.ID] || !ids[two.ID] {
		t.Fatalf("restored notes missing: %v", ids)
	}
}

func TestTrashNotesTrashesNothingWhenOneNoteIsUnknown(t *testing.T) {
	f := newFixture(t)
	note, _ := f.notes.Create("Loose", "b")

	if _, err := f.trash.TrashNotes([]int64{note.ID, 999}); err == nil {
		t.Fatal("TrashNotes(unknown) error = nil")
	}
	if !onShelf(t, f)[note.ID] {
		t.Fatal("a note went to the trash although the action was refused")
	}
	items, _ := f.trash.List()
	if len(items) != 0 {
		t.Fatalf("trash = %+v, want empty", items)
	}
}

func TestANotebookIsOneTrashItemRestoredWhole(t *testing.T) {
	f := newFixture(t)
	if _, err := f.notebooks.Create("Biology", "plum"); err != nil {
		t.Fatal(err)
	}
	if err := f.notebooks.SetFavorite("Biology", true); err != nil {
		t.Fatal(err)
	}
	top, _ := f.notes.CreateIn("Top", "a", "Biology")
	deep, _ := f.notes.CreateIn("Deep", "b", "Biology/Cells")

	item, err := f.trash.TrashNotebook("Biology")
	if err != nil {
		t.Fatalf("TrashNotebook() error = %v", err)
	}
	if item.Kind != KindNotebook || item.Name != "Biology" || item.NoteCount != 2 || item.Color != "plum" {
		t.Fatalf("item = %+v", item)
	}
	shelf, _ := f.notebooks.List()
	if len(shelf) != 1 || !shelf[0].Loose {
		t.Fatalf("shelf = %+v, want only Loose notes", shelf)
	}
	items, _ := f.trash.List()
	if len(items) != 1 {
		t.Fatalf("trash = %+v, want the notebook as one item", items)
	}

	restored, err := f.trash.Restore([]int64{item.ID})
	if err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	if len(restored) != 1 || restored[0].Notebook != "Biology" || restored[0].Renamed {
		t.Fatalf("Restore() = %+v", restored)
	}
	shelf, _ = f.notebooks.List()
	var biology notebooks.Notebook
	for _, notebook := range shelf {
		if notebook.Name == "Biology" {
			biology = notebook
		}
	}
	if biology.NoteCount != 2 || biology.Color != "plum" || !biology.Favorite || len(biology.Sections) != 1 {
		t.Fatalf("restored notebook = %+v", biology)
	}
	if ids := onShelf(t, f); !ids[top.ID] || !ids[deep.ID] {
		t.Fatalf("restored notes missing: %v", ids)
	}
}

func TestRestoringANotebookWhoseNameIsTakenAddsANumber(t *testing.T) {
	f := newFixture(t)
	if _, err := f.notebooks.Create("Biology", "plum"); err != nil {
		t.Fatal(err)
	}
	item, err := f.trash.TrashNotebook("Biology")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.notebooks.Create("Biology", "moss"); err != nil {
		t.Fatal(err)
	}

	restored, err := f.trash.Restore([]int64{item.ID})
	if err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	if restored[0].Notebook != "Biology 2" || !restored[0].Renamed {
		t.Fatalf("Restore() = %+v, want Biology 2", restored)
	}
}

func TestRestoringANoteWhoseNotebookIsInTheTrashMakesItLoose(t *testing.T) {
	f := newFixture(t)
	if _, err := f.notebooks.Create("Biology", "plum"); err != nil {
		t.Fatal(err)
	}
	note, _ := f.notes.CreateIn("Cells", "a", "Biology")
	batch, err := f.trash.TrashNotes([]int64{note.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.trash.TrashNotebook("Biology"); err != nil {
		t.Fatal(err)
	}

	restored, err := f.trash.Restore(batch.ItemIDs())
	if err != nil {
		t.Fatalf("Restore() error = %v", err)
	}
	if restored[0].Notebook != "" || restored[0].Section != "" {
		t.Fatalf("Restore() = %+v, want Loose notes", restored)
	}
}

func TestDeleteForeverAndEmptyTrashRemoveNotesAndFiles(t *testing.T) {
	f := newFixture(t)
	one, _ := f.notes.Create("One", "a")
	two, _ := f.notes.Create("Two", "b")
	batch, err := f.trash.TrashNotes([]int64{one.ID, two.ID})
	if err != nil {
		t.Fatal(err)
	}

	deleted, err := f.trash.DeleteForever([]int64{batch.Items[0].ID})
	if err != nil || deleted != 1 {
		t.Fatalf("DeleteForever() = %d, %v", deleted, err)
	}
	if _, err := f.notes.Get(one.ID); err == nil {
		t.Fatal("note still exists after Delete forever")
	}
	emptied, err := f.trash.Empty()
	if err != nil || emptied != 1 {
		t.Fatalf("Empty() = %d, %v", emptied, err)
	}
	if _, err := f.notes.Get(two.ID); err == nil {
		t.Fatal("note still exists after Empty trash")
	}
	entries, _ := os.ReadDir(filepath.Join(f.filesDir, notes.TrashFolder))
	if len(entries) != 0 {
		t.Fatalf("trash folder still holds %v", entries)
	}
	if _, err := f.trash.DeleteForever([]int64{batch.Items[0].ID}); !errors.Is(err, notes.ErrTrashItemNotFound) {
		t.Fatalf("DeleteForever(gone) error = %v", err)
	}
}

func TestPurgeExpiredDeletesOnlyItemsOlderThanThirtyDays(t *testing.T) {
	f := newFixture(t)
	old, _ := f.notes.Create("Old", "a")
	recent, _ := f.notes.Create("Recent", "b")
	if _, err := f.trash.TrashNotes([]int64{old.ID}); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(10 * 24 * time.Hour)
	if _, err := f.trash.TrashNotes([]int64{recent.ID}); err != nil {
		t.Fatal(err)
	}

	f.now = f.now.Add(25 * 24 * time.Hour)
	purged, err := f.trash.PurgeExpired()
	if err != nil || purged != 1 {
		t.Fatalf("PurgeExpired() = %d, %v, want 1", purged, err)
	}
	items, _ := f.trash.List()
	if len(items) != 1 || items[0].Name != "Recent" {
		t.Fatalf("trash = %+v, want only the recent item", items)
	}
}

// switchingWorkspaceProvider hands out the first workspace once it is armed,
// then the second one: the user opened another workspace while a purge that
// started in the first was still running.
type switchingWorkspaceProvider struct {
	current *workspace.Workspace
	next    *workspace.Workspace
	armed   bool
}

func (p *switchingWorkspaceProvider) Current() (*workspace.Workspace, error) {
	current := p.current
	if p.armed {
		p.current, p.armed = p.next, false
	}
	return current, nil
}

func TestPurgeExpiredStaysInTheWorkspaceItStartedIn(t *testing.T) {
	first := dbtest.NewWorkspace(t)
	second := dbtest.NewWorkspace(t)
	provider := &switchingWorkspaceProvider{current: first.Workspace}
	noteService := notes.NewService(provider)
	shelf := notebooks.NewService(provider, noteService)
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	service := NewService(noteService, shelf)
	service.now = func() time.Time { return now }

	old, _ := noteService.Create("Old", "a")
	oldBatch, err := service.TrashNotes([]int64{old.ID})
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(35 * 24 * time.Hour)
	provider.current = second.Workspace
	fresh, _ := noteService.Create("Fresh", "b")
	freshBatch, err := service.TrashNotes([]int64{fresh.ID})
	if err != nil {
		t.Fatal(err)
	}
	if oldBatch.Items[0].ID != freshBatch.Items[0].ID {
		t.Fatalf("item ids = %d and %d, want the same id in both workspaces", oldBatch.Items[0].ID, freshBatch.Items[0].ID)
	}

	provider.current, provider.next, provider.armed = first.Workspace, second.Workspace, true
	purged, err := service.PurgeExpired()
	if err != nil || purged != 1 {
		t.Fatalf("PurgeExpired() = %d, %v, want 1", purged, err)
	}

	provider.current = second.Workspace
	items, err := service.List()
	if err != nil || len(items) != 1 || items[0].Name != "Fresh" {
		t.Fatalf("second workspace trash = %+v, %v, want the fresh item kept", items, err)
	}
	itemDir := filepath.Join(second.FilesDir, notes.TrashFolder, strconv.FormatInt(freshBatch.Items[0].ID, 10))
	if entries, err := os.ReadDir(itemDir); err != nil || len(entries) != 1 {
		t.Fatalf("fresh item folder = %v, %v, want its note file kept", entries, err)
	}
	provider.current = first.Workspace
	if items, err := service.List(); err != nil || len(items) != 0 {
		t.Fatalf("first workspace trash = %+v, %v, want the expired item purged", items, err)
	}
}
