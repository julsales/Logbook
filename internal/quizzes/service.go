package quizzes

import (
	"database/sql"
	"fmt"
	"strings"

	"logbook/internal/notes"
	"logbook/internal/workspace"
)

type QuestionDraft struct {
	Prompt string
	Answer string
	Area   string
}

func usableQuizQuestions(questions []generatedQuestion) []generatedQuestion {
	usable := make([]generatedQuestion, 0, len(questions))
	for _, question := range questions {
		if strings.TrimSpace(question.Prompt) == "" || strings.TrimSpace(question.Answer) == "" {
			continue
		}
		usable = append(usable, question)
	}
	return usable
}

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
}

func NewService(workspaces workspaceProvider) *Service {
	return &Service{workspaces: workspaces}
}

func (s *Service) Start(noteID int64) (StartResult, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return StartResult{}, err
	}
	note, err := notes.NewService(capturedWorkspace{current}).Get(noteID)
	if err != nil {
		return StartResult{}, err
	}
	return s.startFromBodyOn(current.DB(), noteID, note.BodyMarkdown)
}

// Keep note reconciliation and quiz persistence on the same captured workspace.
type capturedWorkspace struct{ workspace *workspace.Workspace }

func (p capturedWorkspace) Current() (*workspace.Workspace, error) { return p.workspace, nil }

// StartFromBody builds the offline note-body quiz from body. Callers that own
// the note pass the reconciled vault text or the chat selection. This path
// never reads the flashcards table.
func (s *Service) StartFromBody(noteID int64, body string) (StartResult, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return StartResult{}, err
	}
	return s.startFromBodyOn(current.DB(), noteID, body)
}

func (s *Service) startFromBodyOn(db *sql.DB, noteID int64, body string) (StartResult, error) {
	questions := offlineFallbackFromNoteBody(body)
	if len(questions) == 0 {
		return StartResult{}, fmt.Errorf("no quiz material found for this note")
	}
	return s.startQuestionsOn(db, noteID, questions, nil)
}

// StartFromQuestionsThenOn creates an AI quiz and invokes then in the same transaction.
func (s *Service) StartFromQuestionsThenOn(db *sql.DB, noteID int64, drafts []QuestionDraft, then func(*sql.Tx) error) (StartResult, error) {
	if db == nil {
		return StartResult{}, fmt.Errorf("workspace not open")
	}
	questions := make([]generatedQuestion, 0, len(drafts))
	for _, draft := range drafts {
		questions = append(questions, generatedQuestion{Prompt: strings.TrimSpace(draft.Prompt), Answer: strings.TrimSpace(draft.Answer), Area: draft.Area})
	}
	return s.startQuestionsOn(db, noteID, questions, then)
}

func (s *Service) startQuestionsOn(db *sql.DB, noteID int64, questions []generatedQuestion, then func(*sql.Tx) error) (StartResult, error) {
	questions = usableQuizQuestions(questions)
	if len(questions) == 0 {
		return StartResult{}, fmt.Errorf("no quiz material found for this note")
	}
	tx, err := db.Begin()
	if err != nil {
		return StartResult{}, fmt.Errorf("begin quiz transaction: %w", err)
	}
	defer tx.Rollback()

	txRepo := newRepository(tx)
	attempt, err := txRepo.createAttempt(noteID, len(questions))
	if err != nil {
		return StartResult{}, err
	}

	stored := make([]Question, 0, len(questions))
	for index, generated := range questions {
		question, err := txRepo.insertQuestion(attempt.ID, generated.Prompt, generated.Answer, generated.Area, index)
		if err != nil {
			return StartResult{}, err
		}
		stored = append(stored, question)
	}
	if then != nil {
		if err := then(tx); err != nil {
			return StartResult{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return StartResult{}, fmt.Errorf("commit quiz transaction: %w", err)
	}

	return StartResult{Attempt: attempt, Questions: stored}, nil
}

func (s *Service) SubmitAnswer(attemptID, questionID int64, userAnswer string) (Question, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return Question{}, err
	}
	repo := newRepository(current.DB())

	questions, err := repo.listQuestions(attemptID)
	if err != nil {
		return Question{}, err
	}
	var target Question
	found := false
	for _, question := range questions {
		if question.ID == questionID {
			target = question
			found = true
			break
		}
	}
	if !found {
		return Question{}, fmt.Errorf("quiz question not found")
	}

	correct := answersMatch(target.Answer, userAnswer)
	if err := repo.submitAnswer(questionID, userAnswer, correct); err != nil {
		return Question{}, err
	}
	target.UserAnswer = strings.TrimSpace(userAnswer)
	target.Correct = correct
	return target, nil
}

func (s *Service) Complete(attemptID int64) (Attempt, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return Attempt{}, err
	}
	repo := newRepository(current.DB())

	questions, err := repo.listQuestions(attemptID)
	if err != nil {
		return Attempt{}, err
	}
	score := 0
	for _, question := range questions {
		if question.Correct {
			score++
		}
	}
	attempt, err := repo.completeAttempt(attemptID, score)
	if err != nil {
		return Attempt{}, err
	}
	attempt.Questions = questions
	return attempt, nil
}

func (s *Service) ListAttempts(noteID int64) ([]Attempt, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listAttempts(noteID)
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, fmt.Errorf("current workspace: %w", err)
	}
	return current, nil
}
