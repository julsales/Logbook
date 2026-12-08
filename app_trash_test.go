package main

import (
	"testing"
)

func TestTrashMethodsForwardToTheService(t *testing.T) {
	app := newWorkspaceApp(t)
	if _, err := app.CreateNotebook("Biology", "moss"); err != nil {
		t.Fatalf("CreateNotebook() error = %v", err)
	}
	note, err := app.CreateNoteInNotebook("Biology", "", "Cells", "body")
	if err != nil {
		t.Fatalf("CreateNoteInNotebook() error = %v", err)
	}
	loose, err := app.CreateNote("Loose", "body")
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	notebook, err := app.TrashNotebook("Biology")
	if err != nil {
		t.Fatalf("TrashNotebook() error = %v", err)
	}
	batch, err := app.TrashNotes([]int64{loose.ID})
	if err != nil {
		t.Fatalf("TrashNotes() error = %v", err)
	}
	items, err := app.ListTrash()
	if err != nil || len(items) != 2 {
		t.Fatalf("ListTrash() = %+v, %v, want two items", items, err)
	}
	if items[0].PurgeAt == "" || items[0].TrashedAt == "" {
		t.Fatalf("item dates missing: %+v", items[0])
	}

	restored, err := app.RestoreFromTrash([]int64{notebook.ID})
	if err != nil || len(restored) != 1 || restored[0].Notebook != "Biology" {
		t.Fatalf("RestoreFromTrash() = %+v, %v", restored, err)
	}
	if got, _ := app.GetNote(note.ID); got.SourcePath == "" {
		t.Fatalf("restored note has no file: %+v", got)
	}
	if deleted, err := app.DeleteFromTrashForever(batch.ItemIDs()); err != nil || deleted != 1 {
		t.Fatalf("DeleteFromTrashForever() = %d, %v", deleted, err)
	}
	if emptied, err := app.EmptyTrash(); err != nil || emptied != 0 {
		t.Fatalf("EmptyTrash() = %d, %v", emptied, err)
	}
}
