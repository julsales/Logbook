package main

import (
	"testing"

	"logbook/internal/quizgen"
	"logbook/internal/quizzes"
)

func TestAppForwardsQuizArtifactMethods(t *testing.T) {
	app := newWorkspaceApp(t)
	note, err := app.CreateNote("Cells", "Mitochondria make ATP.")
	if err != nil {
		t.Fatal(err)
	}
	quiz, err := app.CreateQuiz(note.ID, "ATP")
	if err != nil {
		t.Fatalf("CreateQuiz() error = %v", err)
	}
	item, err := app.AddQuizItem(quiz.ID, quizzes.ItemInput{Type: quizzes.ItemMultipleChoice, Prompt: "Which organelle makes ATP?", Alternatives: []quizzes.Alternative{{Text: "Nucleus"}, {Text: "Mitochondria", Correct: true}}})
	if err != nil {
		t.Fatalf("AddQuizItem() error = %v", err)
	}
	if _, err := app.UpdateQuizItem(item.ID, quizzes.ItemInput{Type: quizzes.ItemTyped, Prompt: "What makes ATP?", Answer: "Mitochondria"}); err != nil {
		t.Fatalf("UpdateQuizItem() error = %v", err)
	}
	if err := app.ReorderQuizItems(quiz.ID, []int64{item.ID}); err != nil {
		t.Fatalf("ReorderQuizItems() error = %v", err)
	}
	if _, err := app.RenameQuiz(quiz.ID, "Cell energy"); err != nil {
		t.Fatalf("RenameQuiz() error = %v", err)
	}
	view, err := app.StartQuizAttempt(quiz.ID)
	if err != nil {
		t.Fatalf("StartQuizAttempt() error = %v", err)
	}
	answered, err := app.SubmitQuizAnswer(view.Attempt.ID, view.Questions[0].ID, "mitochondria")
	if err != nil || !answered.Correct {
		t.Fatalf("SubmitQuizAnswer() = %+v, %v", answered, err)
	}
	if _, err := app.SubmitQuizChoice(view.Attempt.ID, view.Questions[0].ID, 0); err == nil {
		t.Fatal("SubmitQuizChoice() accepted a typed question")
	}
	if _, err := app.CompleteQuiz(view.Attempt.ID); err != nil {
		t.Fatalf("CompleteQuiz() error = %v", err)
	}
	if attempts, err := app.ListQuizAttemptsForQuiz(quiz.ID); err != nil || len(attempts) != 1 {
		t.Fatalf("ListQuizAttemptsForQuiz() = %+v, %v", attempts, err)
	}
	if attempt, err := app.GetQuizAttempt(view.Attempt.ID); err != nil || attempt.Score != 1 {
		t.Fatalf("GetQuizAttempt() = %+v, %v", attempt, err)
	}
	list, err := app.ListQuizzes(note.ID)
	if err != nil || len(list) != 1 || list[0].Title != "Cell energy" {
		t.Fatalf("ListQuizzes() = %+v, %v", list, err)
	}
	if got, err := app.GetQuiz(quiz.ID); err != nil || len(got.Items) != 1 {
		t.Fatalf("GetQuiz() = %+v, %v", got, err)
	}
	if err := app.DeleteQuizItem(item.ID); err != nil {
		t.Fatalf("DeleteQuizItem() error = %v", err)
	}
	if err := app.DeleteQuiz(quiz.ID); err != nil {
		t.Fatalf("DeleteQuiz() error = %v", err)
	}
	if _, err := app.GetQuizDraft(quiz.ID); err == nil {
		t.Fatal("GetQuizDraft() found a deleted quiz")
	}
	if err := app.DismissQuizDraft(quiz.ID); err != nil {
		t.Fatalf("DismissQuizDraft() error = %v", err)
	}
	if _, err := app.ConfirmQuizDraft(quiz.ID); err == nil {
		t.Fatal("ConfirmQuizDraft() saved a deleted quiz")
	}
}

func TestAppQuizGenerationNeedsTheENEMModelForENEMQuizzes(t *testing.T) {
	app := newWorkspaceApp(t)
	note, err := app.CreateNote("Cells", "Mitochondria make ATP.")
	if err != nil {
		t.Fatal(err)
	}
	if status := app.QuizGenerationStatus(); status.ENEMAvailable || status.ENEMMessage == "" {
		t.Fatalf("QuizGenerationStatus() = %+v, want ENEM unavailable without the model", status)
	}
	if _, err := app.StartQuizGeneration(quizgen.Request{NoteID: note.ID, ModelID: "gemma3:4b", Kind: quizzes.KindENEM}); err == nil {
		t.Fatal("StartQuizGeneration(enem) started without the ENEM model")
	}
	if _, err := app.StartQuizGeneration(quizgen.Request{NoteID: note.ID, ModelID: "bad model!"}); err == nil {
		t.Fatal("StartQuizGeneration() accepted an invalid model id")
	}
}
