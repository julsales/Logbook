package quizzes

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"logbook/internal/notes"
	"logbook/internal/workspace"
)

const (
	offlineQuizTitle = "Fill in the blanks"
	modelQuizTitle   = "Quiz"
	enemQuizTitle    = "ENEM questions"
)

// QuestionDraft is a prompt and typed answer from the earlier one-step quiz
// sources (chat proposals and derived ENEM questions).
type QuestionDraft struct {
	Prompt string
	Answer string
	Area   string
}

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
	judge      AnswerJudge
}

func NewService(workspaces workspaceProvider) *Service {
	return &Service{workspaces: workspaces}
}

// SetJudge adds the judge of typed answers worded differently from the
// expected one. Without it only the text comparison runs.
func (s *Service) SetJudge(judge AnswerJudge) { s.judge = judge }

// Start saves the offline fill-in-the-blank quiz of the reconciled note and starts it.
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
	return s.startQuestionsOn(db, noteID, offlineQuizTitle, questions, nil)
}

// StartFromQuestionsThenOn saves a typed-answer quiz from drafts, starts it
// and invokes then in the same transaction. Drafts with an ENEM area make an
// ENEM quiz.
func (s *Service) StartFromQuestionsThenOn(db *sql.DB, noteID int64, drafts []QuestionDraft, then func(*sql.Tx) error) (StartResult, error) {
	if db == nil {
		return StartResult{}, fmt.Errorf("workspace not open")
	}
	questions := make([]generatedQuestion, 0, len(drafts))
	title := modelQuizTitle
	for _, draft := range drafts {
		if draft.Area != "" {
			title = enemQuizTitle
		}
		questions = append(questions, generatedQuestion{Prompt: strings.TrimSpace(draft.Prompt), Answer: strings.TrimSpace(draft.Answer), Area: draft.Area})
	}
	return s.startQuestionsOn(db, noteID, title, questions, then)
}

func (s *Service) startQuestionsOn(db *sql.DB, noteID int64, title string, questions []generatedQuestion, then func(*sql.Tx) error) (StartResult, error) {
	items := make([]ItemInput, 0, len(questions))
	kind := KindGeneral
	for _, question := range questions {
		item, err := NormalizeItem(ItemInput{Type: ItemTyped, Prompt: question.Prompt, Answer: question.Answer, Area: question.Area})
		if err != nil {
			continue
		}
		if item.Area != "" {
			kind = KindENEM
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return StartResult{}, fmt.Errorf("no quiz material found for this note")
	}
	tx, err := db.Begin()
	if err != nil {
		return StartResult{}, fmt.Errorf("begin quiz transaction: %w", err)
	}
	defer tx.Rollback()

	repo := newRepository(tx)
	quiz, err := repo.insertQuiz(noteID, title, kind, statusSaved)
	if err != nil {
		return StartResult{}, err
	}
	for order, input := range items {
		item, err := repo.insertItem(quiz.ID, input, order)
		if err != nil {
			return StartResult{}, err
		}
		quiz.Items = append(quiz.Items, item)
	}
	attempt, stored, err := startAttempt(repo, quiz)
	if err != nil {
		return StartResult{}, err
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

func (s *Service) repo() (*repository, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()), nil
}

func (s *Service) inTx(run func(*repository) error) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return inTxOn(current.DB(), run)
}

func inTxOn(db *sql.DB, run func(*repository) error) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin quiz transaction: %w", err)
	}
	defer tx.Rollback()
	if err := run(newRepository(tx)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit quiz transaction: %w", err)
	}
	return nil
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	if s == nil || s.workspaces == nil {
		return nil, errors.New("workspace not open")
	}
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, fmt.Errorf("current workspace: %w", err)
	}
	if current == nil || current.DB() == nil {
		return nil, errors.New("workspace not open")
	}
	return current, nil
}
