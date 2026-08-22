package flashcards

import (
	"testing"

	"logbook/internal/notes"
	"logbook/internal/review"
	"logbook/internal/testing/dbtest"
	"logbook/internal/workspace"
)

type staticWorkspaceProvider struct {
	workspace *workspace.Workspace
}

func (p staticWorkspaceProvider) Current() (*workspace.Workspace, error) {
	return p.workspace, nil
}

func TestFlashcardCRUDAndReorder(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	service := NewService(provider, reviewService)

	note, err := noteService.Create("Cells", "Mitochondria produce ATP.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	first, err := service.Create(note.ID, "What produces ATP?", "Mitochondria")
	if err != nil {
		t.Fatalf("Create() first card error = %v", err)
	}
	second, err := service.Create(note.ID, "What is ATP?", "Cell energy currency")
	if err != nil {
		t.Fatalf("Create() second card error = %v", err)
	}
	if first.ReviewItemID == 0 {
		t.Fatal("expected review item created with flashcard")
	}

	updated, err := service.Update(first.ID, "What produces ATP in cells?", "Mitochondria")
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Front != "What produces ATP in cells?" {
		t.Fatalf("updated front = %q", updated.Front)
	}

	if err := service.Reorder(note.ID, []int64{second.ID, first.ID}); err != nil {
		t.Fatalf("Reorder() error = %v", err)
	}
	cards, err := service.ListByNote(note.ID)
	if err != nil {
		t.Fatalf("ListByNote() error = %v", err)
	}
	if len(cards) != 2 || cards[0].ID != second.ID || cards[1].ID != first.ID {
		t.Fatalf("reordered cards = %+v", cards)
	}

	if err := service.Delete(first.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	remaining, err := service.ListByNote(note.ID)
	if err != nil {
		t.Fatalf("ListByNote() after delete error = %v", err)
	}
	if len(remaining) != 1 || remaining[0].ID != second.ID {
		t.Fatalf("remaining cards = %+v", remaining)
	}
}

func TestFlashcardCreateRejectsEmptyFields(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	service := NewService(provider, reviewService)

	note, err := noteService.Create("Cells", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	if _, err := service.Create(note.ID, " ", "Back"); err == nil {
		t.Fatal("expected empty front to be rejected")
	}
	if _, err := service.Create(note.ID, "Front", " "); err == nil {
		t.Fatal("expected empty back to be rejected")
	}

	card, err := service.Create(note.ID, "Question", "Answer")
	if err != nil {
		t.Fatalf("Create() valid card error = %v", err)
	}
	if _, err := service.Update(card.ID, " ", "Answer"); err == nil {
		t.Fatal("expected empty front on update to be rejected")
	}
}
