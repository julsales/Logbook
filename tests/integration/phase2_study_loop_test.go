package integration_test

import (
	"testing"

	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/quizzes"
	"logbook/internal/review"
	"logbook/internal/testing/dbtest"
)

func TestPhase2StudyLoop(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWS{w: fixture.Workspace}
	noteSvc := notes.NewService(provider)
	reviewSvc := review.NewService(provider)
	flashcardSvc := flashcards.NewService(provider, reviewSvc)
	quizSvc := quizzes.NewService(provider)

	note, err := noteSvc.Create("Study Loop", "## Photosynthesis\nPlants convert light.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	card, err := flashcardSvc.Create(note.ID, "What converts light?", "Photosynthesis")
	if err != nil {
		t.Fatalf("Create() flashcard error = %v", err)
	}
	if card.ReviewItemID == 0 {
		t.Fatal("expected review item for flashcard")
	}

	if _, err := reviewSvc.Rate(card.ReviewItemID, "good"); err != nil {
		t.Fatalf("Rate() error = %v", err)
	}
	history, err := reviewSvc.ListHistory(note.ID)
	if err != nil || len(history) != 1 {
		t.Fatalf("ListHistory() = %+v err=%v", history, err)
	}

	started, err := quizSvc.Start(note.ID)
	if err != nil {
		t.Fatalf("Start() quiz error = %v", err)
	}
	if len(started.Questions) == 0 {
		t.Fatal("expected quiz questions")
	}
	question := started.Questions[0]
	if _, err := quizSvc.SubmitAnswer(started.Attempt.ID, question.ID, question.Answer); err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}
	completed, err := quizSvc.Complete(started.Attempt.ID)
	if err != nil || completed.Score != 1 {
		t.Fatalf("Complete() = %+v err=%v", completed, err)
	}

	stored, err := flashcardSvc.ListByNote(note.ID)
	if err != nil || len(stored) != 1 {
		t.Fatalf("ListByNote() after loop = %+v err=%v", stored, err)
	}
}
