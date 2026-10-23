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
	if question.Prompt == "Capital of France?" || question.Answer == "France" {
		t.Fatalf("quiz reused the flashcard prompt or the heading %+v", question)
	}
	if !strings.Contains(question.Prompt, "____") || !strings.Contains(question.Prompt, "capital") || !answersMatch(question.Answer, "Paris") || answerAppearsInPrompt(question.Prompt, question.Answer) {
		t.Fatalf("offline question = %+v, want a cloze for the note sentence", question)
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

func TestOfflineFallbackRejectsAnswersReadableFromThePrompt(t *testing.T) {
	bodies := []string{
		"## ATP Synthase\nATP\nSynthase",
		"## France\nFrance.",
		"- Remember photosynthesis drives **photosynthesis**",
	}
	for _, body := range bodies {
		for _, question := range offlineFallbackFromNoteBody(body) {
			if answerAppearsInPrompt(question.Prompt, question.Answer) || strings.Contains(normalizeAnswer(question.Prompt), normalizeAnswer(question.Answer)) {
				t.Fatalf("body %q scoring key is in the prompt: %+v", body, question)
			}
		}
	}
}

func TestOfflineFallbackClozesBulletsAndSkipsFences(t *testing.T) {
	questions := offlineFallbackFromNoteBody("# Biology\n- Plants convert light into chemical energy\n- Cells store extra word\n")
	if len(questions) != 2 {
		t.Fatalf("questions = %+v, want one cloze per bullet", questions)
	}
	for _, question := range questions {
		if strings.Contains(question.Answer, "\n") || strings.Contains(question.Answer, "-") || !strings.Contains(question.Prompt, "____") || utf8.RuneCountInString(question.Answer) > 24 {
			t.Fatalf("expected a single-word cloze, got %+v", question)
		}
	}
	fenced := offlineFallbackFromNoteBody("```\n## Example\nsecret answer here\n```\n")
	if len(fenced) != 0 {
		t.Fatalf("fenced heading produced %+v", fenced)
	}
}

func TestOfflineFallbackTriesAnotherBlankWhenTheFirstLeaks(t *testing.T) {
	for _, body := range []string{
		"- Cells store extra word",
		"- Plants store energy as energy",
	} {
		questions := offlineFallbackFromNoteBody(body)
		if len(questions) != 1 || !strings.Contains(questions[0].Prompt, "____") || answerAppearsInPrompt(questions[0].Prompt, questions[0].Answer) {
			t.Fatalf("%q => %+v", body, questions)
		}
	}
}

func TestOfflineFallbackKeepsTheBlankWhenTheLineIsLong(t *testing.T) {
	words := make([]string, 80)
	for i := range words {
		words[i] = "token" + strings.Repeat("x", 2) + string(rune('a'+(i%26))) + string(rune('a'+((i/26)%26)))
	}
	words[len(words)-1] = "photosynthesis"
	questions := offlineFallbackFromNoteBody("- " + strings.Join(words, " "))
	if len(questions) != 1 {
		t.Fatalf("questions = %+v", questions)
	}
	question := questions[0]
	if !strings.Contains(question.Prompt, "____") || utf8.RuneCountInString(question.Prompt) > 160 || answerAppearsInPrompt(question.Prompt, question.Answer) {
		t.Fatalf("question = %+v runes=%d", question, utf8.RuneCountInString(question.Prompt))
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

func TestStartFromBodyUsesProvidedText(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	noteService := notes.NewService(provider)
	quizService := NewService(provider)

	note, err := noteService.Create("Quiz", "Hi")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	started, err := quizService.StartFromBody(note.ID, "Cells store extra energy for later use.")
	if err != nil {
		t.Fatalf("StartFromBody() error = %v", err)
	}
	if len(started.Questions) != 1 || !strings.Contains(started.Questions[0].Prompt, "Cells") || strings.Contains(started.Questions[0].Prompt, "Hi") {
		t.Fatalf("questions = %+v, want a cloze of the provided sentence", started.Questions)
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
