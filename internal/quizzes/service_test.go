package quizzes

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"logbook/internal/flashcards"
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

func TestStartQuizIgnoresFlashcards(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	flashcardService := flashcards.NewService(provider, reviewService)
	quizService := NewService(provider)

	note, err := noteService.Create("Quiz", "## France\nThe capital is Paris.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := flashcardService.Create(note.ID, "Capital of France?", "Paris"); err != nil {
		t.Fatalf("Create() flashcard error = %v", err)
	}

	started, err := quizService.Start(note.ID)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if len(started.Questions) != 1 {
		t.Fatalf("questions = %+v", started.Questions)
	}

	question := started.Questions[0]
	if question.Prompt == "Capital of France?" || question.Answer == "Paris" || question.Answer == "France" {
		t.Fatalf("quiz reused flashcard or heading %+v", question)
	}
	if question.Answer != "The capital is Paris." || strings.Contains(question.Prompt, question.Answer) {
		t.Fatalf("offline question revealed or dropped the section body: %+v", question)
	}
	answered, err := quizService.SubmitAnswer(started.Attempt.ID, question.ID, question.Answer)
	if err != nil {
		t.Fatalf("SubmitAnswer() error = %v", err)
	}
	if !answered.Correct {
		t.Fatalf("expected correct answer, got %+v", answered)
	}

	completed, err := quizService.Complete(started.Attempt.ID)
	if err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if completed.Score != 1 || completed.Total != 1 {
		t.Fatalf("completed = %+v", completed)
	}
}

func TestStartQuizFromNoteHeadings(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	quizService := NewService(provider)

	note, err := noteService.Create("Quiz", "## Photosynthesis\nPlants convert light.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}

	started, err := quizService.Start(note.ID)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if len(started.Questions) == 0 {
		t.Fatal("expected generated questions from headings")
	}
}

func TestGenerateFromBodyLimitsQuestions(t *testing.T) {
	body := ""
	for i := 0; i < 20; i++ {
		body += "## Section " + string(rune('A'+i)) + "\nFacts about section " + string(rune('A'+i)) + ".\n"
	}
	questions := offlineFallbackFromNoteBody(body)
	if len(questions) != 10 {
		t.Fatalf("expected 10 questions, got %d", len(questions))
	}
}

func TestOfflineFallbackHidesTheAnswerAndKeepsRunes(t *testing.T) {
	questions := offlineFallbackFromNoteBody("- Plants convert light into chemical energy\n")
	if len(questions) != 1 {
		t.Fatalf("questions = %+v", questions)
	}
	if strings.Contains(questions[0].Prompt, questions[0].Answer) || questions[0].Answer == "" {
		t.Fatalf("bullet question revealed the answer: %+v", questions[0])
	}
	long := strings.Repeat("é", 8) + " " + strings.Repeat("ü", 8) + " " + strings.Repeat("ñ", 8) + " " + strings.Repeat("ø", 40)
	got := truncateRunes(long, 20)
	if !utf8.ValidString(got) || !strings.HasSuffix(got, "…") {
		t.Fatalf("truncateRunes() = %q", got)
	}
}

func TestAnswersMatchIgnoresCaseAndSpacing(t *testing.T) {
	if !answersMatch("Paris", "  paris ") {
		t.Fatal("expected case-insensitive match")
	}
}

func TestStartQuizFallsBackWhenFlashcardsEmpty(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	reviewService := review.NewService(provider)
	flashcardService := flashcards.NewService(provider, reviewService)
	quizService := NewService(provider)

	note, err := noteService.Create("Quiz", "## Photosynthesis\nPlants convert light.")
	if err != nil {
		t.Fatalf("Create() note error = %v", err)
	}
	if _, err := flashcardService.Create(note.ID, "  ", " "); err == nil {
		t.Fatal("expected empty flashcard to be rejected")
	}
	if _, err := fixture.Workspace.DB().Exec(
		`INSERT INTO flashcards (note_id, front, back, sort_order, created_at, updated_at) VALUES (?, '', '', 0, 'now', 'now')`,
		note.ID,
	); err != nil {
		t.Fatalf("seed empty flashcard: %v", err)
	}

	started, err := quizService.Start(note.ID)
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if len(started.Questions) == 0 {
		t.Fatal("expected generated questions from headings when flashcards are empty")
	}
}

func TestStartFromQuestionsThenOn_rollsBackWhenCallbackFails(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	quizService := NewService(provider)
	note, err := noteService.Create("Quiz", "Body")
	if err != nil {
		t.Fatal(err)
	}
	_, err = quizService.StartFromQuestionsThenOn(fixture.Workspace.DB(), note.ID, []QuestionDraft{
		{Prompt: "one", Answer: "one"},
		{Prompt: "two", Answer: "two"},
		{Prompt: "three", Answer: "three"},
	}, func(*sql.Tx) error { return errors.New("consume failed") })
	if err == nil {
		t.Fatal("StartFromQuestionsThenOn() error = nil, want callback error")
	}
	var count int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM quiz_attempts`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("quiz attempts = %d, want 0 after rollback", count)
	}
}
