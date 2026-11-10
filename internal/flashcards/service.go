package flashcards

import (
	"database/sql"
	"fmt"

	"logbook/internal/review"
	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
	reviews    *review.Service
}

func NewService(workspaces workspaceProvider, reviews *review.Service) *Service {
	return &Service{workspaces: workspaces, reviews: reviews}
}

func (s *Service) ListByNote(noteID int64) ([]Flashcard, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listByNote(noteID)
}

// CardDraft is a front/back pair waiting to be persisted.
type CardDraft struct {
	Front string
	Back  string
	// ENEM origin, kept so review history can be grouped by area.
	ENEMArea           string
	ENEMBaseQuestionID string
}

func (s *Service) Create(noteID int64, front, back string) (Flashcard, error) {
	cards, err := s.createMany(noteID, []CardDraft{{Front: front, Back: back}}, nil)
	if err != nil {
		return Flashcard{}, err
	}
	return cards[0], nil
}

// CreateMany inserts every draft and its review item in one transaction.
func (s *Service) CreateMany(noteID int64, drafts []CardDraft) ([]Flashcard, error) {
	return s.createMany(noteID, drafts, nil)
}

// CreateManyThen inserts every draft in one transaction, then runs then before commit.
func (s *Service) CreateManyThen(noteID int64, drafts []CardDraft, then func(*sql.Tx) error) ([]Flashcard, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return s.CreateManyThenOn(current.DB(), noteID, drafts, then)
}

// CreateManyThenOn inserts drafts on the provided database in one transaction.
func (s *Service) CreateManyThenOn(db *sql.DB, noteID int64, drafts []CardDraft, then func(*sql.Tx) error) ([]Flashcard, error) {
	return s.CreateManyThenCardsOn(db, noteID, drafts, withoutCards(then))
}

// CreateManyThenCardsOn is CreateManyThenOn for callers that must link the
// created cards to their source rows before commit.
func (s *Service) CreateManyThenCardsOn(db *sql.DB, noteID int64, drafts []CardDraft, then func(*sql.Tx, []Flashcard) error) ([]Flashcard, error) {
	if db == nil {
		return nil, fmt.Errorf("workspace not open")
	}
	return s.createManyOn(db, noteID, drafts, then)
}

func withoutCards(then func(*sql.Tx) error) func(*sql.Tx, []Flashcard) error {
	if then == nil {
		return nil
	}
	return func(tx *sql.Tx, _ []Flashcard) error { return then(tx) }
}

func (s *Service) createMany(noteID int64, drafts []CardDraft, then func(*sql.Tx) error) ([]Flashcard, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return s.createManyOn(current.DB(), noteID, drafts, withoutCards(then))
}

func (s *Service) createManyOn(db *sql.DB, noteID int64, drafts []CardDraft, then func(*sql.Tx, []Flashcard) error) ([]Flashcard, error) {
	if len(drafts) == 0 {
		return nil, fmt.Errorf("flashcard drafts are required")
	}
	normalized := make([]CardDraft, 0, len(drafts))
	for _, draft := range drafts {
		front := normalizeText(draft.Front)
		back := normalizeText(draft.Back)
		if front == "" || back == "" {
			return nil, fmt.Errorf("flashcard front and back are required")
		}
		normalized = append(normalized, CardDraft{Front: front, Back: back, ENEMArea: draft.ENEMArea, ENEMBaseQuestionID: draft.ENEMBaseQuestionID})
	}

	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin flashcard transaction: %w", err)
	}
	defer tx.Rollback()

	repo := newRepository(tx)
	sortOrder, err := repo.nextSortOrder(noteID)
	if err != nil {
		return nil, err
	}

	cards := make([]Flashcard, 0, len(normalized))
	for i, draft := range normalized {
		card, err := repo.create(noteID, draft, sortOrder+i)
		if err != nil {
			return nil, err
		}
		reviewItemID, err := s.reviews.CreateForFlashcard(noteID, card.ID, tx)
		if err != nil {
			return nil, err
		}
		card.ReviewItemID = reviewItemID
		cards = append(cards, card)
	}
	if then != nil {
		if err := then(tx, cards); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit flashcard transaction: %w", err)
	}
	return cards, nil
}

func (s *Service) Update(id int64, front, back string) (Flashcard, error) {
	front = normalizeText(front)
	back = normalizeText(back)
	if front == "" || back == "" {
		return Flashcard{}, fmt.Errorf("flashcard front and back are required")
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Flashcard{}, err
	}
	return newRepository(current.DB()).update(id, front, back)
}

func (s *Service) Delete(id int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return fmt.Errorf("begin delete transaction: %w", err)
	}
	defer tx.Rollback()

	if err := newRepository(tx).delete(id); err != nil {
		return err
	}
	if err := newReviewDeleter(tx).deleteForFlashcard(id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) Reorder(noteID int64, orderedIDs []int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return fmt.Errorf("begin reorder transaction: %w", err)
	}
	defer tx.Rollback()

	if err := newRepository(tx).reorder(noteID, orderedIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, fmt.Errorf("current workspace: %w", err)
	}
	return current, nil
}

type flashcardExec interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func newReviewDeleter(db flashcardExec) reviewDeleteRepo {
	return reviewDeleteRepo{db: db}
}

type reviewDeleteRepo struct {
	db flashcardExec
}

func (r reviewDeleteRepo) deleteForFlashcard(flashcardID int64) error {
	if _, err := r.db.Exec(
		`DELETE FROM review_items WHERE item_type = 'flashcard' AND json_extract(payload_json, '$.flashcard_id') = ?`,
		flashcardID,
	); err != nil {
		return fmt.Errorf("delete review item for flashcard: %w", err)
	}
	return nil
}
