package review

import (
	"errors"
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

type fakeExclusions struct {
	noteIDs []int64
}

func (f fakeExclusions) NotesOutOfReview() ([]int64, error) {
	return f.noteIDs, nil
}

// excludedFixture has one due card in a note that stays in review and one in a
// note left out of it, the left-out one being older.
func excludedFixture(t *testing.T) (service *Service, kept int64, leftOut int64) {
	t.Helper()
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	service = NewService(provider)
	noteService := notes.NewService(provider)

	ids := make([]int64, 0, 2)
	for _, title := range []string{"Left out", "Kept"} {
		note, err := noteService.Create(title, "Body")
		if err != nil {
			t.Fatalf("Create() note error = %v", err)
		}
		flashcardID := insertFlashcard(t, fixture, note.ID, title, "Back")
		if _, err := service.CreateForFlashcard(note.ID, flashcardID, fixture.DB()); err != nil {
			t.Fatalf("CreateForFlashcard() error = %v", err)
		}
		ids = append(ids, note.ID)
	}
	service.LeaveOut(fakeExclusions{noteIDs: []int64{ids[0]}})
	return service, ids[1], ids[0]
}

func TestListDueSkipsNotesLeftOutOfReviewBeforeTheLimit(t *testing.T) {
	service, kept, _ := excludedFixture(t)

	due, err := service.ListDue(1)
	if err != nil {
		t.Fatalf("ListDue() error = %v", err)
	}
	if len(due) != 1 || due[0].NoteID != kept {
		t.Fatalf("due = %+v, want only the card of note %d", due, kept)
	}
}

func TestCountDueByNoteSkipsNotesLeftOutOfReview(t *testing.T) {
	service, kept, leftOut := excludedFixture(t)

	counts, err := service.CountDueByNote()
	if err != nil {
		t.Fatalf("CountDueByNote() error = %v", err)
	}
	if counts[kept] != 1 || counts[leftOut] != 0 {
		t.Fatalf("counts = %v, want only note %d", counts, kept)
	}
}

func TestListDueForNotesStillReviewsANoteLeftOutWhenAskedFor(t *testing.T) {
	service, _, leftOut := excludedFixture(t)

	due, err := service.ListDueForNotes([]int64{leftOut}, 10)
	if err != nil {
		t.Fatalf("ListDueForNotes() error = %v", err)
	}
	if len(due) != 1 || due[0].NoteID != leftOut {
		t.Fatalf("due = %+v, want the card of note %d", due, leftOut)
	}
}

func TestLeavingANoteOutDropsItsCardsFromTheQueueAndCounts(t *testing.T) {
	service, kept, other := excludedFixture(t)
	service.LeaveOut(nil)

	if err := service.SetNoteInReview(other, false); err != nil {
		t.Fatalf("SetNoteInReview() error = %v", err)
	}
	choice, err := service.NoteChoice(other)
	if err != nil || choice != (NoteChoice{InReview: false, NotebookInReview: true}) {
		t.Fatalf("NoteChoice() = %+v, %v, want the note out of review", choice, err)
	}
	due, err := service.ListDue(10)
	if err != nil {
		t.Fatalf("ListDue() error = %v", err)
	}
	if len(due) != 1 || due[0].NoteID != kept {
		t.Fatalf("due = %+v, want only the card of note %d", due, kept)
	}
	counts, err := service.CountDueByNote()
	if err != nil {
		t.Fatalf("CountDueByNote() error = %v", err)
	}
	if counts[kept] != 1 || counts[other] != 0 {
		t.Fatalf("counts = %v, want only note %d", counts, kept)
	}
	scoped, err := service.ListDueForNotes([]int64{other}, 10)
	if err != nil || len(scoped) != 1 {
		t.Fatalf("ListDueForNotes() = %+v, %v, want the note's card", scoped, err)
	}

	if err := service.SetNoteInReview(other, true); err != nil {
		t.Fatalf("SetNoteInReview() error = %v", err)
	}
	choice, err = service.NoteChoice(other)
	if err != nil || choice != (NoteChoice{InReview: true, NotebookInReview: true}) {
		t.Fatalf("NoteChoice() = %+v, %v, want the note in review", choice, err)
	}
	due, err = service.ListDue(10)
	if err != nil || len(due) != 2 {
		t.Fatalf("ListDue() = %+v, %v, want both cards", due, err)
	}
}

func TestSetNoteInReviewRejectsAnUnknownNote(t *testing.T) {
	service, _, _ := excludedFixture(t)

	if err := service.SetNoteInReview(999999, false); !errors.Is(err, ErrNoteNotFound) {
		t.Fatalf("SetNoteInReview() error = %v, want ErrNoteNotFound", err)
	}
}

func TestNoteChoiceSaysWhenTheNotebookIsOutOfReview(t *testing.T) {
	service, _, leftOut := excludedFixture(t)

	choice, err := service.NoteChoice(leftOut)
	if err != nil || choice != (NoteChoice{InReview: true, NotebookInReview: false}) {
		t.Fatalf("NoteChoice() = %+v, %v, want the notebook out of review", choice, err)
	}
}

func TestNotesLeftOutListsOnlyTheNotesTickedOffOneByOne(t *testing.T) {
	service, _, other := excludedFixture(t)
	service.LeaveOut(nil)

	if got, err := service.NotesLeftOut(); err != nil || len(got) != 0 {
		t.Fatalf("NotesLeftOut() = %v, %v, want none", got, err)
	}
	if err := service.SetNoteInReview(other, false); err != nil {
		t.Fatalf("SetNoteInReview() error = %v", err)
	}
	got, err := service.NotesLeftOut()
	if err != nil || len(got) != 1 || got[0] != other {
		t.Fatalf("NotesLeftOut() = %v, %v, want [%d]", got, err, other)
	}
}
