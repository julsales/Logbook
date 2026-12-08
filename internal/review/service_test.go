package review

import (
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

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

func insertFlashcard(t *testing.T, fixture *dbtest.WorkspaceFixture, noteID int64, front, back string) int64 {
	t.Helper()
	result, err := fixture.DB().Exec(
		`INSERT INTO flashcards (note_id, front, back, sort_order, created_at, updated_at) VALUES (?, ?, ?, 0, datetime('now'), datetime('now'))`,
		noteID, front, back,
	)
	if err != nil {
		t.Fatalf("insert flashcard: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("flashcard id: %v", err)
	}
	return id
}

func TestNewFlashcardStartsInNewState(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)

	note, err := noteService.Create("Review", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	flashcardID := insertFlashcard(t, fixture, note.ID, "Front", "Back")
	reviewItemID, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB())
	if err != nil {
		t.Fatalf("CreateForFlashcard() error = %v", err)
	}

	item, err := reviewService.GetItem(reviewItemID)
	if err != nil {
		t.Fatalf("GetItem() error = %v", err)
	}
	if item.State != fsrs.New {
		t.Fatalf("initial state = %v, want New", item.State)
	}
}

func TestRateCardUpdatesDueDateAndWritesLog(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)

	note, err := noteService.Create("Review", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	flashcardID := insertFlashcard(t, fixture, note.ID, "Front", "Back")
	reviewItemID, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB())
	if err != nil {
		t.Fatalf("CreateForFlashcard() error = %v", err)
	}

	before, err := reviewService.GetItem(reviewItemID)
	if err != nil {
		t.Fatalf("GetItem() before error = %v", err)
	}

	updated, err := reviewService.Rate(reviewItemID, "good")
	if err != nil {
		t.Fatalf("Rate() error = %v", err)
	}
	if updated.DueAt == "" || updated.DueAt == before.DueAt {
		t.Fatalf("dueAt unchanged: before=%q after=%q", before.DueAt, updated.DueAt)
	}

	history, err := reviewService.ListHistory(note.ID)
	if err != nil {
		t.Fatalf("ListHistory() error = %v", err)
	}
	if len(history) != 1 || history[0].Result != "good" {
		t.Fatalf("history = %+v", history)
	}
}

func TestAllRatingsSupported(t *testing.T) {
	ratings := []string{"again", "hard", "good", "easy"}
	for _, rating := range ratings {
		if _, err := parseRating(rating); err != nil {
			t.Fatalf("parseRating(%q) error = %v", rating, err)
		}
	}
}

func TestReviewTransactionRollsBackWhenNotCommitted(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)

	note, err := noteService.Create("Review", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	flashcardID := insertFlashcard(t, fixture, note.ID, "Front", "Back")
	reviewItemID, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB())
	if err != nil {
		t.Fatalf("CreateForFlashcard() error = %v", err)
	}
	before, err := reviewService.GetItem(reviewItemID)
	if err != nil {
		t.Fatalf("GetItem() error = %v", err)
	}

	tx, err := fixture.DB().Begin()
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	repo := newRepository(tx)
	item, err := repo.get(reviewItemID)
	if err != nil {
		t.Fatalf("get review item error = %v", err)
	}
	payload, err := decodePayload(item.PayloadJSON)
	if err != nil {
		t.Fatalf("decode payload error = %v", err)
	}
	scheduler := NewScheduler()
	updated, err := scheduler.Rate(payload, "good", time.Now().UTC())
	if err != nil {
		t.Fatalf("Rate() error = %v", err)
	}
	encoded, err := encodePayload(updated.FlashcardID, updated.Card)
	if err != nil {
		t.Fatalf("encode payload error = %v", err)
	}
	if err := repo.updatePayloadAndDue(reviewItemID, encoded, scheduler.DueAt(updated)); err != nil {
		t.Fatalf("updatePayloadAndDue() error = %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback() error = %v", err)
	}

	after, err := reviewService.GetItem(reviewItemID)
	if err != nil {
		t.Fatalf("GetItem() after rollback error = %v", err)
	}
	if after.DueAt != before.DueAt {
		t.Fatalf("dueAt changed after rollback: before=%q after=%q", before.DueAt, after.DueAt)
	}
}

func TestListDueIncludesCreatedCard(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)

	note, err := noteService.Create("Review", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	flashcardID := insertFlashcard(t, fixture, note.ID, "Front", "Back")
	if _, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB()); err != nil {
		t.Fatalf("CreateForFlashcard() error = %v", err)
	}

	due, err := reviewService.ListDue(10)
	if err != nil {
		t.Fatalf("ListDue() error = %v", err)
	}
	if len(due) != 1 {
		t.Fatalf("due cards = %+v", due)
	}
}

func TestListDueForNotesKeepsOnlyCardsOfThoseNotes(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)

	noteIDs := make([]int64, 0, 3)
	for _, title := range []string{"Cells", "Plants", "History"} {
		note, err := noteService.Create(title, "Body")
		if err != nil {
			t.Fatalf("Create() note error = %v", err)
		}
		flashcardID := insertFlashcard(t, fixture, note.ID, title+" front", "Back")
		if _, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB()); err != nil {
			t.Fatalf("CreateForFlashcard() error = %v", err)
		}
		noteIDs = append(noteIDs, note.ID)
	}

	due, err := reviewService.ListDueForNotes([]int64{noteIDs[0], noteIDs[2]}, 10)
	if err != nil {
		t.Fatalf("ListDueForNotes() error = %v", err)
	}
	if len(due) != 2 || due[0].NoteID != noteIDs[0] || due[1].NoteID != noteIDs[2] {
		t.Fatalf("due cards = %+v, want the cards of notes %d and %d", due, noteIDs[0], noteIDs[2])
	}

	limited, err := reviewService.ListDueForNotes(noteIDs, 1)
	if err != nil {
		t.Fatalf("ListDueForNotes() limited error = %v", err)
	}
	if len(limited) != 1 {
		t.Fatalf("limited due cards = %+v, want 1", limited)
	}
}

func TestListDueForNotesWithNoNotesIsEmpty(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)

	note, err := noteService.Create("Cells", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	flashcardID := insertFlashcard(t, fixture, note.ID, "Front", "Back")
	if _, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB()); err != nil {
		t.Fatalf("CreateForFlashcard() error = %v", err)
	}

	due, err := reviewService.ListDueForNotes(nil, 10)
	if err != nil {
		t.Fatalf("ListDueForNotes() error = %v", err)
	}
	if due == nil || len(due) != 0 {
		t.Fatalf("due cards = %#v, want an empty list", due)
	}
}

func TestListDueSkipsCardsOfNotesInTheTrash(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)

	note, err := noteService.Create("Review", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	flashcardID := insertFlashcard(t, fixture, note.ID, "Front", "Back")
	if _, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB()); err != nil {
		t.Fatalf("CreateForFlashcard() error = %v", err)
	}
	item, err := noteService.TrashNote(note.ID, time.Now())
	if err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}

	if due, _ := reviewService.ListDue(10); len(due) != 0 {
		t.Fatalf("ListDue() = %+v, want no card of a trashed note", due)
	}
	if due, _ := reviewService.ListDueForNotes([]int64{note.ID}, 10); len(due) != 0 {
		t.Fatalf("ListDueForNotes() = %+v, want no card of a trashed note", due)
	}
	if _, err := noteService.RestoreNote(item.ID); err != nil {
		t.Fatalf("RestoreNote() error = %v", err)
	}
	if due, _ := reviewService.ListDue(10); len(due) != 1 {
		t.Fatalf("ListDue() after restore = %+v, want the card back", due)
	}
}

func TestCountDueByNoteCountsEveryDueCardWithoutALimit(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)

	counts := map[string]int{"Cells": 3, "Plants": 1}
	noteIDs := map[string]int64{}
	for _, title := range []string{"Cells", "Plants", "Empty"} {
		note, err := noteService.Create(title, "Body")
		if err != nil {
			t.Fatalf("Create() note error = %v", err)
		}
		noteIDs[title] = note.ID
		for i := 0; i < counts[title]; i++ {
			flashcardID := insertFlashcard(t, fixture, note.ID, title+" front", "Back")
			if _, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB()); err != nil {
				t.Fatalf("CreateForFlashcard() error = %v", err)
			}
		}
	}

	got, err := reviewService.CountDueByNote()
	if err != nil {
		t.Fatalf("CountDueByNote() error = %v", err)
	}
	if len(got) != 2 || got[noteIDs["Cells"]] != 3 || got[noteIDs["Plants"]] != 1 {
		t.Fatalf("CountDueByNote() = %v, want Cells 3 and Plants 1 only", got)
	}
}

func TestCountDueByNoteSkipsCardsOfNotesInTheTrash(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	reviewService := NewService(provider)
	noteService := notes.NewService(provider)
	note, err := noteService.Create("Review", "Body")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	flashcardID := insertFlashcard(t, fixture, note.ID, "Front", "Back")
	if _, err := reviewService.CreateForFlashcard(note.ID, flashcardID, fixture.DB()); err != nil {
		t.Fatalf("CreateForFlashcard() error = %v", err)
	}
	if _, err := noteService.TrashNote(note.ID, time.Now()); err != nil {
		t.Fatalf("TrashNote() error = %v", err)
	}

	got, err := reviewService.CountDueByNote()
	if err != nil {
		t.Fatalf("CountDueByNote() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("CountDueByNote() = %v, want no card of a trashed note", got)
	}
}
