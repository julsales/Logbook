package studytools

import (
	"database/sql"
	"errors"
	"fmt"

	"logbook/internal/flashcards"
	"logbook/internal/quizzes"
	"logbook/internal/workspace"
)

var (
	ErrProposalNotFound = errors.New("study proposal not found")
	ErrAlreadyConsumed  = errors.New("study proposal already consumed")
	ErrWrongNote        = errors.New("study proposal belongs to another note")
	ErrWrongKind        = errors.New("study proposal has the wrong kind")
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Proposal struct {
	ID        int64     `json:"id"`
	NoteID    int64     `json:"noteId"`
	Candidate Candidate `json:"candidate"`
	CreatedAt string    `json:"createdAt"`
	UpdatedAt string    `json:"updatedAt"`
}

type Service struct {
	workspaces workspaceProvider
	flashcards *flashcards.Service
	quizzes    *quizzes.Service
}

func NewService(workspaces workspaceProvider, cards *flashcards.Service, quizService *quizzes.Service) *Service {
	return &Service{workspaces: workspaces, flashcards: cards, quizzes: quizService}
}

// Propose validates a candidate before storing a pending typed proposal.
func (s *Service) Propose(noteID int64, candidate Candidate) (Proposal, error) {
	candidate, err := NormalizeCandidate(candidate)
	if err != nil {
		return Proposal{}, err
	}
	current, err := s.currentWorkspace()
	if err != nil {
		return Proposal{}, err
	}
	return s.ProposeOn(current.DB(), noteID, candidate)
}

// ProposeOn stores a validated proposal in the explicitly captured workspace DB.
func (s *Service) ProposeOn(db *sql.DB, noteID int64, candidate Candidate) (Proposal, error) {
	if db == nil {
		return Proposal{}, errors.New("workspace not open")
	}
	candidate, err := NormalizeCandidate(candidate)
	if err != nil {
		return Proposal{}, err
	}
	pending, err := insertProposal(db, noteID, proposalDBKind(candidate.Kind), candidate)
	if err != nil {
		return Proposal{}, err
	}
	return proposalFromPending(pending, candidate), nil
}

// ProposeJSON strictly decodes and validates a model payload before persistence.
func (s *Service) ProposeJSON(noteID int64, payload []byte) (Proposal, error) {
	candidate, err := DecodeCandidate(payload)
	if err != nil {
		return Proposal{}, err
	}
	return s.Propose(noteID, candidate)
}

// ProposeFromInput applies the source-size boundary before validating/persisting output.
func (s *Service) ProposeFromInput(noteID int64, input string, candidate Candidate) (Proposal, error) {
	if err := ValidateInput(input); err != nil {
		return Proposal{}, err
	}
	return s.Propose(noteID, candidate)
}

// ProposeFromInputOn validates input and stores a proposal in the captured DB.
func (s *Service) ProposeFromInputOn(db *sql.DB, noteID int64, input string, candidate Candidate) (Proposal, error) {
	if err := ValidateInput(input); err != nil {
		return Proposal{}, err
	}
	return s.ProposeOn(db, noteID, candidate)
}

// Dismiss removes a pending typed proposal. A missing row is already dismissed.
func (s *Service) Dismiss(noteID, proposalID int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	pending, err := getProposal(current.DB(), proposalID)
	if errors.Is(err, ErrProposalNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if pending.NoteID != noteID {
		return ErrWrongNote
	}
	if pending.Kind != proposalKindFlashcards && pending.Kind != proposalKindQuiz {
		return ErrWrongKind
	}
	err = deleteProposal(current.DB(), pending.ID, noteID, pending.Kind)
	if errors.Is(err, ErrProposalNotFound) {
		return nil
	}
	return err
}

func (s *Service) GetProposal(id int64) (Proposal, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return Proposal{}, err
	}
	pending, err := getProposal(current.DB(), id)
	if err != nil {
		return Proposal{}, err
	}
	candidate, err := DecodeCandidate([]byte(pending.Payload))
	if err != nil {
		return Proposal{}, fmt.Errorf("decode stored study proposal: %w", err)
	}
	return proposalFromPending(pending, candidate), nil
}

func (s *Service) ConfirmFlashcards(noteID, proposalID int64) ([]flashcards.Flashcard, error) {
	if s.flashcards == nil {
		return nil, errors.New("flashcard service is not ready")
	}
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	pending, candidate, err := s.loadForConsume(current.DB(), noteID, proposalID, KindFlashcards)
	if err != nil {
		return nil, err
	}
	drafts := make([]flashcards.CardDraft, len(candidate.Items))
	for i, item := range candidate.Items {
		drafts[i] = flashcards.CardDraft{Front: item.Front, Back: item.Back}
	}
	cards, err := s.flashcards.CreateManyThenOn(current.DB(), noteID, drafts, func(tx *sql.Tx) error {
		return consumeProposal(tx, pending.ID, noteID, pending.Kind)
	})
	if err != nil {
		return nil, err
	}
	return cards, nil
}

func (s *Service) StartQuiz(noteID, proposalID int64) (quizzes.StartResult, error) {
	if s.quizzes == nil {
		return quizzes.StartResult{}, errors.New("quiz service is not ready")
	}
	current, err := s.currentWorkspace()
	if err != nil {
		return quizzes.StartResult{}, err
	}
	pending, candidate, err := s.loadForConsume(current.DB(), noteID, proposalID, KindQuiz)
	if err != nil {
		return quizzes.StartResult{}, err
	}
	drafts := make([]quizzes.QuestionDraft, len(candidate.Items))
	for i, item := range candidate.Items {
		drafts[i] = quizzes.QuestionDraft{Prompt: item.Prompt, Answer: item.Answer}
	}
	return s.quizzes.StartFromQuestionsThenOn(current.DB(), noteID, drafts, func(tx *sql.Tx) error {
		return consumeProposal(tx, pending.ID, noteID, pending.Kind)
	})
}

func (s *Service) loadForConsume(db *sql.DB, noteID, proposalID int64, want Kind) (pendingProposal, Candidate, error) {
	pending, err := getProposal(db, proposalID)
	if err != nil {
		return pendingProposal{}, Candidate{}, err
	}
	if pending.NoteID != noteID {
		return pendingProposal{}, Candidate{}, ErrWrongNote
	}
	if pending.Kind != proposalDBKind(want) {
		return pendingProposal{}, Candidate{}, ErrWrongKind
	}
	candidate, err := DecodeCandidate([]byte(pending.Payload))
	if err != nil {
		return pendingProposal{}, Candidate{}, fmt.Errorf("decode study proposal: %w", err)
	}
	return pending, candidate, nil
}

func proposalDBKind(kind Kind) string {
	if kind == KindFlashcards {
		return proposalKindFlashcards
	}
	return proposalKindQuiz
}

func proposalFromPending(pending pendingProposal, candidate Candidate) Proposal {
	return Proposal{ID: pending.ID, NoteID: pending.NoteID, Candidate: candidate, CreatedAt: pending.CreatedAt, UpdatedAt: pending.UpdatedAt}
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
