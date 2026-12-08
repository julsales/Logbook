package review

import (
	"fmt"
	"time"

	"logbook/internal/workspace"
)

type workspaceProvider interface {
	Current() (*workspace.Workspace, error)
}

type Service struct {
	workspaces workspaceProvider
	scheduler  *Scheduler
}

func NewService(workspaces workspaceProvider) *Service {
	return &Service{workspaces: workspaces, scheduler: NewScheduler()}
}

func (s *Service) CreateForFlashcard(noteID, flashcardID int64, db reviewDatabase) (int64, error) {
	now := time.Now().UTC()
	payload := s.scheduler.NewPayload(flashcardID, now)
	encoded, err := encodePayload(payload.FlashcardID, payload.Card)
	if err != nil {
		return 0, err
	}
	return newRepository(db).createForFlashcard(noteID, flashcardID, encoded, s.scheduler.DueAt(payload))
}

func (s *Service) DeleteForFlashcard(flashcardID int64) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return newRepository(current.DB()).deleteForFlashcard(flashcardID)
}

func (s *Service) ListDue(limit int) ([]DueCard, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return newRepository(current.DB()).listDue(limit, now)
}

// ListDueForNotes lists the due cards of the given notes, for a review of one
// notebook or one note. No notes means no cards.
func (s *Service) ListDueForNotes(noteIDs []int64, limit int) ([]DueCard, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return newRepository(current.DB()).listDueForNotes(noteIDs, limit, now)
}

// CountDueByNote counts the due cards of each note. Unlike ListDue it is not
// capped, so a total built from it stays right however large the backlog.
func (s *Service) CountDueByNote() (map[int64]int, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return newRepository(current.DB()).countDueByNote(now)
}

func (s *Service) Rate(reviewItemID int64, rating string) (DueCard, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return DueCard{}, err
	}

	parsedRating, err := parseRating(rating)
	if err != nil {
		return DueCard{}, err
	}

	tx, err := current.DB().Begin()
	if err != nil {
		return DueCard{}, fmt.Errorf("begin review transaction: %w", err)
	}
	defer tx.Rollback()

	repo := newRepository(tx)
	item, err := repo.get(reviewItemID)
	if err != nil {
		return DueCard{}, err
	}
	payload, err := s.scheduler.ParsePayload(item.PayloadJSON)
	if err != nil {
		return DueCard{}, err
	}

	now := time.Now().UTC()
	updated, err := s.scheduler.Rate(payload, rating, now)
	if err != nil {
		return DueCard{}, err
	}
	encoded, err := encodePayload(updated.FlashcardID, updated.Card)
	if err != nil {
		return DueCard{}, err
	}
	dueAt := s.scheduler.DueAt(updated)
	if err := repo.updatePayloadAndDue(reviewItemID, encoded, dueAt); err != nil {
		return DueCard{}, err
	}
	if err := repo.insertLog(reviewItemID, ratingName(parsedRating)); err != nil {
		return DueCard{}, err
	}
	if err := tx.Commit(); err != nil {
		return DueCard{}, fmt.Errorf("commit review transaction: %w", err)
	}

	var front, back string
	err = current.DB().QueryRow(`SELECT front, back FROM flashcards WHERE id = ?`, updated.FlashcardID).Scan(&front, &back)
	if err != nil {
		return DueCard{}, fmt.Errorf("load flashcard after review: %w", err)
	}

	return DueCard{
		ReviewItemID: reviewItemID,
		FlashcardID:  updated.FlashcardID,
		NoteID:       item.NoteID,
		Front:        front,
		Back:         back,
		DueAt:        dueAt,
		State:        stateName(updated.Card.State),
	}, nil
}

func (s *Service) PreviewRatings(reviewItemID int64) ([]RatingPreview, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	item, err := newRepository(current.DB()).get(reviewItemID)
	if err != nil {
		return nil, err
	}
	payload, err := s.scheduler.ParsePayload(item.PayloadJSON)
	if err != nil {
		return nil, err
	}
	return s.scheduler.Preview(payload, time.Now().UTC())
}

func (s *Service) ListHistory(noteID int64) ([]HistoryEntry, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	return newRepository(current.DB()).listHistoryForNote(noteID)
}

func (s *Service) GetItem(reviewItemID int64) (Item, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return Item{}, err
	}
	return newRepository(current.DB()).get(reviewItemID)
}

func (s *Service) currentWorkspace() (*workspace.Workspace, error) {
	current, err := s.workspaces.Current()
	if err != nil {
		return nil, fmt.Errorf("current workspace: %w", err)
	}
	return current, nil
}
