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

func (s *Service) Create(noteID int64, front, back string) (Flashcard, error) {
	front = normalizeText(front)
	back = normalizeText(back)
	if front == "" || back == "" {
		return Flashcard{}, fmt.Errorf("flashcard front and back are required")
	}

	current, err := s.currentWorkspace()
	if err != nil {
		return Flashcard{}, err
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return Flashcard{}, fmt.Errorf("begin flashcard transaction: %w", err)
	}
	defer tx.Rollback()

	repo := newRepository(tx)
	sortOrder, err := repo.nextSortOrder(noteID)
	if err != nil {
		return Flashcard{}, err
	}
	card, err := repo.create(noteID, front, back, sortOrder)
	if err != nil {
		return Flashcard{}, err
	}
	reviewItemID, err := s.reviews.CreateForFlashcard(noteID, card.ID, tx)
	if err != nil {
		return Flashcard{}, err
	}
	card.ReviewItemID = reviewItemID
	if err := tx.Commit(); err != nil {
		return Flashcard{}, fmt.Errorf("commit flashcard transaction: %w", err)
	}
	return card, nil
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
