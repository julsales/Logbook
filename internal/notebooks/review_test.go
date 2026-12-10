package notebooks

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func notesOutOfReview(t *testing.T, f fixture) []int64 {
	t.Helper()
	ids, err := f.service.NotesOutOfReview()
	if err != nil {
		t.Fatalf("NotesOutOfReview() error = %v", err)
	}
	slices.Sort(ids)
	return ids
}

func TestEveryNotebookStartsInReview(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", ""); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := f.service.CreateNote("Biology", "", "Cells", "Body"); err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	shelf, err := f.service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	for _, notebook := range shelf {
		if notebook.OutOfReview {
			t.Fatalf("notebook %q starts out of review", notebook.Name)
		}
	}
	if ids := notesOutOfReview(t, f); len(ids) != 0 {
		t.Fatalf("notes out of review = %v, want none", ids)
	}
}

func TestLeavingANotebookOutCoversItsSectionsOnly(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"Biology", "History"} {
		if _, err := f.service.Create(name, ""); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}
	if err := f.service.CreateSection("Biology", "Genetics"); err != nil {
		t.Fatalf("CreateSection() error = %v", err)
	}
	var want []int64
	for _, section := range []string{"", "Genetics"} {
		note, err := f.service.CreateNote("Biology", section, "Cells "+section, "Body")
		if err != nil {
			t.Fatalf("CreateNote() error = %v", err)
		}
		want = append(want, note.ID)
	}
	if _, err := f.service.CreateNote("History", "", "Rome", "Body"); err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	if err := f.service.SetInReview("Biology", false); err != nil {
		t.Fatalf("SetInReview() error = %v", err)
	}

	shelf, err := f.service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if !find(t, shelf, "Biology").OutOfReview || find(t, shelf, "History").OutOfReview {
		t.Fatalf("shelf = %+v", shelf)
	}
	slices.Sort(want)
	if got := notesOutOfReview(t, f); !slices.Equal(got, want) {
		t.Fatalf("notes out of review = %v, want %v", got, want)
	}

	if err := f.service.SetInReview("Biology", true); err != nil {
		t.Fatalf("SetInReview() error = %v", err)
	}
	if got := notesOutOfReview(t, f); len(got) != 0 {
		t.Fatalf("notes out of review = %v, want none", got)
	}
}

func TestLooseNotesCanBeLeftOutOfReview(t *testing.T) {
	f := newFixture(t)
	loose, err := f.service.CreateNote("", "", "Idea", "Body")
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	if err := f.service.SetInReview("", false); err != nil {
		t.Fatalf("SetInReview() error = %v", err)
	}

	if got := notesOutOfReview(t, f); !slices.Equal(got, []int64{loose.ID}) {
		t.Fatalf("notes out of review = %v, want %v", got, loose.ID)
	}
}

func TestRenameAndRestoreKeepANotebookOutOfReview(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", "coral"); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := f.service.SetInReview("Biology", false); err != nil {
		t.Fatalf("SetInReview() error = %v", err)
	}

	renamed, err := f.service.Rename("Biology", "Life")
	if err != nil {
		t.Fatalf("Rename() error = %v", err)
	}
	if !renamed.OutOfReview {
		t.Fatal("rename put the notebook back in review")
	}

	saved, err := f.service.Metadata("Life")
	if err != nil {
		t.Fatalf("Metadata() error = %v", err)
	}
	if err := f.service.Forget("Life"); err != nil {
		t.Fatalf("Forget() error = %v", err)
	}
	if err := f.service.RestoreMetadata("Life", saved); err != nil {
		t.Fatalf("RestoreMetadata() error = %v", err)
	}
	shelf, err := f.service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if !find(t, shelf, "Life").OutOfReview {
		t.Fatal("restore put the notebook back in review")
	}
}

func TestANewNotebookStartsInReviewEvenWhenItsNameWasLeftOutBefore(t *testing.T) {
	f := newFixture(t)
	if _, err := f.service.Create("Biology", ""); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := f.service.SetInReview("Biology", false); err != nil {
		t.Fatalf("SetInReview() error = %v", err)
	}
	// Removed in a file manager: the app never forgot its stored choice.
	if err := os.Remove(filepath.Join(f.filesDir, "Biology")); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	if _, err := f.service.Create("Biology", ""); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	shelf, err := f.service.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if find(t, shelf, "Biology").OutOfReview {
		t.Fatal("a new notebook starts out of review")
	}
}
