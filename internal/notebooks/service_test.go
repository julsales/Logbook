package notebooks

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	service  *Service
	notes    *notes.Service
	filesDir string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	ws := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: ws.Workspace}
	noteService := notes.NewService(provider)
	return fixture{service: NewService(provider, noteService), notes: noteService, filesDir: ws.FilesDir}
}

func find(t *testing.T, shelf []Notebook, name string) Notebook {
	t.Helper()
	for _, notebook := range shelf {
		if notebook.Name == name {
			return notebook
		}
	}
	t.Fatalf("notebook %q not on the shelf %+v", name, shelf)
	return Notebook{}
}

func TestCreateMakesAnEmptyFolderWithItsColour(t *testing.T) {
	f := newFixture(t)

	created, err := f.service.Create("Biology", "coral")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.Name != "Biology" || created.Color != "coral" || created.NoteCount != 0 || created.Loose {
		t.Fatalf("created = %+v", created)
	}
	info, err := os.Stat(filepath.Join(f.filesDir, "Biology"))
	if err != nil || !info.IsDir() {
		t.Fatalf("notebook folder missing: %v", err)
	}
	entries, _ := os.ReadDir(filepath.Join(f.filesDir, "Biology"))
	if len(entries) != 0 {
		t.Fatalf("new notebook folder is not empty: %v", entries)
	}
}

func TestCreateWithARepeatedNameAddsANumber(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	available, err := f.service.AvailableName("biology")
	if err != nil {
		t.Fatalf("AvailableName() error = %v", err)
	}
	if available != "biology 2" {
		t.Fatalf("AvailableName() = %q, want %q", available, "biology 2")
	}
	second, err := f.service.Create("Biology", "moss")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	third, err := f.service.Create("Biology", "moss")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if second.Name != "Biology 2" || third.Name != "Biology 3" {
		t.Fatalf("names = %q, %q; want Biology 2, Biology 3", second.Name, third.Name)
	}
}

func TestCreateRejectsUnsafeNamesAndUnknownColours(t *testing.T) {
	f := newFixture(t)
	names := []string{"", "   ", ".", "..", "../outside", "a/b", `a\b`, ".hidden", "imports", "Imports", "CON", "nul", "bad:name", "tail.", "x\x00y", strings.Repeat("n", 81)}
	for _, name := range names {
		if _, err := f.service.Create(name, "petrol"); !errors.Is(err, ErrInvalidName) {
			t.Errorf("Create(%q) error = %v, want ErrInvalidName", name, err)
		}
	}
	if _, err := f.service.Create("Chemistry", "magenta"); !errors.Is(err, ErrInvalidColor) {
		t.Errorf("Create(colour magenta) error = %v, want ErrInvalidColor", err)
	}
	entries, _ := os.ReadDir(f.filesDir)
	for _, entry := range entries {
		if entry.Name() != ".logbook" {
			t.Errorf("a rejected call created %q", entry.Name())
		}
	}
}

func TestListGroupsNotesByFolderAndSection(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	loose, _ := f.notes.Create("Reading list", "x")
	root, _ := f.notes.CreateIn("Reading plan", "x", "Biology")
	cell, _ := f.notes.CreateIn("Cell respiration", "x", "Biology/Cells")
	deep, _ := f.notes.CreateIn("Krebs", "x", "Biology/Cells/Cycles")
	if err := f.service.CreateSection("Biology", "Plants"); err != nil {
		t.Fatalf("CreateSection() error = %v", err)
	}
	// A folder made outside the app is a notebook too.
	if err := os.MkdirAll(filepath.Join(f.filesDir, "History"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	shelf, err := f.service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(shelf) != 3 {
		t.Fatalf("len(shelf) = %d, want Biology, History and Loose notes: %+v", len(shelf), shelf)
	}
	biology := find(t, shelf, "Biology")
	if biology.NoteCount != 3 || len(biology.NoteIDs) != 1 || biology.NoteIDs[0] != root.ID {
		t.Fatalf("biology = %+v", biology)
	}
	if len(biology.Sections) != 2 || biology.Sections[0].Name != "Cells" || biology.Sections[1].Name != "Plants" {
		t.Fatalf("sections = %+v", biology.Sections)
	}
	if got := biology.Sections[0].NoteIDs; len(got) != 2 || got[0] != cell.ID || got[1] != deep.ID {
		t.Fatalf("Cells notes = %v, want the note in Cells and the one nested under it", got)
	}
	if len(biology.Sections[1].NoteIDs) != 0 {
		t.Fatalf("Plants should be empty: %+v", biology.Sections[1])
	}
	last := shelf[len(shelf)-1]
	if !last.Loose || last.Name != "" || last.Color != ColorNeutral || len(last.NoteIDs) != 1 || last.NoteIDs[0] != loose.ID {
		t.Fatalf("loose notes = %+v", last)
	}
	history := find(t, shelf, "History")
	if !validColor(history.Color) {
		t.Fatalf("a folder without metadata needs a default colour, got %q", history.Color)
	}
}

func TestListIgnoresAppFoldersLegacyImportsAndSymlinks(t *testing.T) {
	f := newFixture(t)
	legacy, err := f.notes.CreateImportedWithPath("Old", "x", "obsidian", "imports/obsidian/0123456789abcdef/Old.md")
	if err != nil {
		t.Fatalf("CreateImportedWithPath() error = %v", err)
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(f.filesDir, "Linked")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	shelf, err := f.service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(shelf) != 1 || !shelf[0].Loose {
		t.Fatalf("shelf = %+v, want only Loose notes", shelf)
	}
	if len(shelf[0].NoteIDs) != 1 || shelf[0].NoteIDs[0] != legacy.ID {
		t.Fatalf("a note imported before notebooks existed should be a loose note: %+v", shelf[0])
	}
}

func TestFavouritesComeFirstThenNamesThenLooseNotes(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"Math", "Biology", "History"} {
		if _, err := f.service.Create(name, "petrol"); err != nil {
			t.Fatalf("Create(%q) error = %v", name, err)
		}
	}
	if err := f.service.SetFavorite("Math", true); err != nil {
		t.Fatalf("SetFavorite() error = %v", err)
	}

	shelf, _ := f.service.List()
	var order []string
	for _, notebook := range shelf {
		order = append(order, notebook.Name)
	}
	if strings.Join(order, ",") != "Math,Biology,History," {
		t.Fatalf("order = %v, want Math (favourite), Biology, History, Loose notes", order)
	}
	if !shelf[0].Favorite || shelf[0].FavoritedAt == "" {
		t.Fatalf("favourite flag and time not stored: %+v", shelf[0])
	}

	if err := f.service.SetFavorite("", true); err != nil {
		t.Fatalf("SetFavorite(loose) error = %v", err)
	}
	if err := f.service.SetFavorite("Math", false); err != nil {
		t.Fatalf("SetFavorite(false) error = %v", err)
	}
	shelf, _ = f.service.List()
	if !shelf[0].Loose || !shelf[0].Favorite || shelf[1].Name != "Biology" {
		t.Fatalf("shelf after changes = %+v", shelf)
	}
	if err := f.service.SetFavorite("Nope", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("SetFavorite(missing) error = %v, want ErrNotFound", err)
	}
}

func TestRenameMovesTheFolderItsNotesAndItsMetadata(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Bio", "plum"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := f.service.SetFavorite("Bio", true); err != nil {
		t.Fatalf("SetFavorite() error = %v", err)
	}
	note, _ := f.notes.CreateIn("Cells", "body", "Bio/Cells")

	renamed, err := f.service.Rename("Bio", "Biology")
	if err != nil {
		t.Fatalf("Rename() error = %v", err)
	}
	if renamed.Name != "Biology" || renamed.Color != "plum" || !renamed.Favorite || renamed.NoteCount != 1 {
		t.Fatalf("renamed = %+v", renamed)
	}
	moved, err := f.notes.Get(note.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !strings.HasPrefix(moved.SourcePath, "Biology/Cells/") || moved.BodyMarkdown != "body" {
		t.Fatalf("note after rename = %+v", moved)
	}
	shelf, _ := f.service.List()
	if len(shelf) != 2 {
		t.Fatalf("shelf = %+v, want Biology and Loose notes", shelf)
	}
}

func TestRenameRefusesATakenOrUnsafeName(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"Bio", "History"} {
		if _, err := f.service.Create(name, "petrol"); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}
	if _, err := f.service.Rename("Bio", "history"); !errors.Is(err, ErrNameTaken) {
		t.Fatalf("Rename(taken) error = %v, want ErrNameTaken", err)
	}
	if _, err := f.service.Rename("Bio", "../Bio"); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("Rename(unsafe) error = %v, want ErrInvalidName", err)
	}
	if _, err := f.service.Rename("", "Loose"); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("Rename(loose notes) error = %v, want ErrInvalidName", err)
	}
	if _, err := f.service.Rename("Missing", "Other"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Rename(missing) error = %v, want ErrNotFound", err)
	}
}

func TestMetadataTravelsWithANotebookThatLeavesAndComesBack(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "plum"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := f.service.SetFavorite("Biology", true); err != nil {
		t.Fatalf("SetFavorite() error = %v", err)
	}

	saved, err := f.service.Metadata("Biology")
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}
	if saved.Color != "plum" || !saved.Favorite || saved.FavoritedAt == "" {
		t.Fatalf("Metadata() = %+v", saved)
	}
	if _, err := f.service.Metadata(""); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("Metadata(loose notes) error = %v, want ErrInvalidName", err)
	}
	if err := f.service.Forget("Biology"); err != nil {
		t.Fatalf("Forget() error = %v", err)
	}
	if err := os.Rename(filepath.Join(f.filesDir, "Biology"), filepath.Join(f.filesDir, "Biology 2")); err != nil {
		t.Fatal(err)
	}
	if err := f.service.RestoreMetadata("Biology 2", saved); err != nil {
		t.Fatalf("RestoreMetadata() error = %v", err)
	}
	shelf, _ := f.service.List()
	restored := find(t, shelf, "Biology 2")
	if restored.Color != "plum" || !restored.Favorite || restored.FavoritedAt != saved.FavoritedAt {
		t.Fatalf("restored = %+v, want the saved colour and favourite", restored)
	}
}

func TestMoveNotesMovesASelectionAndUndoPutsEachNoteBack(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := f.service.Create("Chemistry", "coral"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	loose, _ := f.notes.Create("Loose", "a")
	inSection, _ := f.notes.CreateIn("Cells", "b", "Biology/Cells")

	batch, err := f.service.MoveNotes([]int64{loose.ID, inSection.ID}, "Chemistry", "Atoms")
	if err != nil {
		t.Fatalf("MoveNotes() error = %v", err)
	}
	want := []NoteMove{
		{NoteID: loose.ID, ToNotebook: "Chemistry", ToSection: "Atoms"},
		{NoteID: inSection.ID, FromNotebook: "Biology", FromSection: "Cells", ToNotebook: "Chemistry", ToSection: "Atoms"},
	}
	if len(batch.Moves) != 2 || batch.Moves[0] != want[0] || batch.Moves[1] != want[1] {
		t.Fatalf("MoveNotes() = %+v, want %+v", batch.Moves, want)
	}
	shelf, _ := f.service.List()
	if chemistry := find(t, shelf, "Chemistry"); chemistry.NoteCount != 2 {
		t.Fatalf("Chemistry = %+v, want both notes", chemistry)
	}

	undone, err := f.service.UndoMove(batch)
	if err != nil {
		t.Fatalf("UndoMove() error = %v", err)
	}
	if len(undone.Moves) != 2 {
		t.Fatalf("UndoMove() = %+v", undone)
	}
	for _, check := range []struct {
		id       int64
		notebook string
		section  string
	}{{loose.ID, "", ""}, {inSection.ID, "Biology", "Cells"}} {
		note, err := f.notes.Get(check.id)
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if notebook, section := Placement(note.SourcePath); notebook != check.notebook || section != check.section {
			t.Fatalf("note %d is in %q/%q, want %q/%q", check.id, notebook, section, check.notebook, check.section)
		}
	}
}

func TestUndoMoveSendsANoteWhoseNotebookIsGoneToLooseNotes(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := f.service.Create("Chemistry", "coral"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	note, _ := f.notes.CreateIn("Cells", "b", "Biology")
	batch, err := f.service.MoveNotes([]int64{note.ID}, "Chemistry", "")
	if err != nil {
		t.Fatalf("MoveNotes() error = %v", err)
	}
	if err := os.Remove(filepath.Join(f.filesDir, "Biology")); err != nil {
		t.Fatal(err)
	}

	if _, err := f.service.UndoMove(batch); err != nil {
		t.Fatalf("UndoMove() error = %v", err)
	}
	back, _ := f.notes.Get(note.ID)
	if notebook, _ := Placement(back.SourcePath); notebook != "" {
		t.Fatalf("note is in %q, want Loose notes", notebook)
	}
}

func TestMoveNotesMovesNothingWhenOneNoteIsNotOnTheShelf(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	note, _ := f.notes.Create("Loose", "a")

	if _, err := f.service.MoveNotes([]int64{note.ID, 999}, "Biology", ""); err == nil {
		t.Fatal("MoveNotes(unknown note) error = nil")
	}
	if _, err := f.service.MoveNotes([]int64{note.ID}, "Missing", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("MoveNotes(missing notebook) error = %v, want ErrNotFound", err)
	}
	kept, _ := f.notes.Get(note.ID)
	if notebook, _ := Placement(kept.SourcePath); notebook != "" {
		t.Fatalf("note moved to %q although the move was refused", notebook)
	}
}

func TestMoveNotePutsANoteInANotebookSectionAndBack(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := f.service.CreateSection("Biology", "Cells"); err != nil {
		t.Fatalf("CreateSection() error = %v", err)
	}
	note, _ := f.notes.Create("Mitochondria", "body")

	moved, err := f.service.MoveNote(note.ID, "Biology", "Cells")
	if err != nil {
		t.Fatalf("MoveNote() error = %v", err)
	}
	if notebook, section := Placement(moved.SourcePath); notebook != "Biology" || section != "Cells" {
		t.Fatalf("placement = %q, %q", notebook, section)
	}
	if _, err := f.service.MoveNote(note.ID, "Nowhere", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("MoveNote(missing notebook) error = %v, want ErrNotFound", err)
	}
	if _, err := f.service.MoveNote(note.ID, "Biology", "../.."); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("MoveNote(unsafe section) error = %v, want ErrInvalidName", err)
	}
	if _, err := f.service.MoveNote(note.ID, "", "Cells"); !errors.Is(err, ErrInvalidName) {
		t.Fatalf("MoveNote(section without notebook) error = %v, want ErrInvalidName", err)
	}
	back, err := f.service.MoveNote(note.ID, "", "")
	if err != nil {
		t.Fatalf("MoveNote(loose) error = %v", err)
	}
	if notebook, _ := Placement(back.SourcePath); notebook != "" {
		t.Fatalf("note should be loose again, got %q", back.SourcePath)
	}
}

func TestCreateNoteStartsInTheNotebookSection(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "petrol"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	note, err := f.service.CreateNote("Biology", "Cells", "Untitled", "")
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	if notebook, section := Placement(note.SourcePath); notebook != "Biology" || section != "Cells" {
		t.Fatalf("placement = %q, %q", notebook, section)
	}
	if _, err := f.service.CreateNote("Ghost", "", "Untitled", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("CreateNote(missing notebook) error = %v, want ErrNotFound", err)
	}
}

func TestSetColorStoresTheChoice(t *testing.T) {
	f := newFixture(t)
	if err := os.MkdirAll(filepath.Join(f.filesDir, "History"), 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := f.service.SetColor("History", "kraft"); err != nil {
		t.Fatalf("SetColor() error = %v", err)
	}
	if err := f.service.SetColor("History", "pink"); !errors.Is(err, ErrInvalidColor) {
		t.Fatalf("SetColor(pink) error = %v, want ErrInvalidColor", err)
	}
	shelf, _ := f.service.List()
	if got := find(t, shelf, "History").Color; got != "kraft" {
		t.Fatalf("colour = %q, want kraft", got)
	}
}

func TestPlacement(t *testing.T) {
	cases := []struct{ path, notebook, section string }{
		{"12-note.md", "", ""},
		{"Biology/a.md", "Biology", ""},
		{"Biology/Cells/a.md", "Biology", "Cells"},
		{"Biology/Cells/Deep/a.md", "Biology", "Cells"},
		{`Biology\Cells\a.md`, "Biology", "Cells"},
		{"imports/pdf/a.md", "", ""},
		{"imports/obsidian/abc/Bio/a.md", "", ""},
		{".logbook/snapshots/1-2.md", "", ""},
		{"", "", ""},
	}
	for _, c := range cases {
		notebook, section := Placement(c.path)
		if notebook != c.notebook || section != c.section {
			t.Errorf("Placement(%q) = %q, %q; want %q, %q", c.path, notebook, section, c.notebook, c.section)
		}
	}
}
