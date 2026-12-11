package quizzes

import (
	"database/sql"
	"errors"
	"fmt"
)

// CreateQuiz starts an empty saved quiz for manual editing.
func (s *Service) CreateQuiz(noteID int64, title string) (Quiz, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Quiz{}, err
	}
	repo, err := s.repo()
	if err != nil {
		return Quiz{}, err
	}
	return repo.insertQuiz(noteID, title, KindGeneral, statusSaved)
}

func (s *Service) RenameQuiz(quizID int64, title string) (Quiz, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Quiz{}, err
	}
	repo, err := s.repo()
	if err != nil {
		return Quiz{}, err
	}
	if err := repo.renameQuiz(quizID, title); err != nil {
		return Quiz{}, err
	}
	return s.getQuiz(repo, quizID)
}

// DeleteQuiz deletes a quiz, its items and its attempts.
func (s *Service) DeleteQuiz(quizID int64) error {
	repo, err := s.repo()
	if err != nil {
		return err
	}
	return repo.deleteQuiz(quizID)
}

// ListQuizzes lists a note's saved quizzes, newest first. Drafts are left out.
func (s *Service) ListQuizzes(noteID int64) ([]QuizSummary, error) {
	repo, err := s.repo()
	if err != nil {
		return nil, err
	}
	return repo.listSummaries(noteID)
}

// GetQuiz returns a saved quiz with its items and answers, for editing.
func (s *Service) GetQuiz(quizID int64) (Quiz, error) {
	repo, err := s.repo()
	if err != nil {
		return Quiz{}, err
	}
	return s.getQuiz(repo, quizID)
}

func (s *Service) getQuiz(repo *repository, quizID int64) (Quiz, error) {
	row, err := repo.getSavedQuiz(quizID)
	if err != nil {
		return Quiz{}, err
	}
	quiz := row.Quiz
	if quiz.Items, err = repo.listItems(quizID); err != nil {
		return Quiz{}, err
	}
	return quiz, nil
}

func (s *Service) AddItem(quizID int64, input ItemInput) (Item, error) {
	item, err := NormalizeItem(input)
	if err != nil {
		return Item{}, err
	}
	var added Item
	err = s.inTx(func(repo *repository) error {
		if _, err := repo.getSavedQuiz(quizID); err != nil {
			return err
		}
		order, err := repo.nextSortOrder(quizID)
		if err != nil {
			return err
		}
		if added, err = repo.insertItem(quizID, item, order); err != nil {
			return err
		}
		return repo.touchQuiz(quizID)
	})
	return added, err
}

func (s *Service) UpdateItem(itemID int64, input ItemInput) (Item, error) {
	item, err := NormalizeItem(input)
	if err != nil {
		return Item{}, err
	}
	var updated Item
	err = s.inTx(func(repo *repository) error {
		current, err := s.savedItem(repo, itemID)
		if err != nil {
			return err
		}
		if err := repo.updateItem(itemID, item); err != nil {
			return err
		}
		updated = itemFromInput(itemID, current.QuizID, item, current.SortOrder)
		updated.Origin = current.Origin
		return repo.touchQuiz(current.QuizID)
	})
	return updated, err
}

func (s *Service) DeleteItem(itemID int64) error {
	return s.inTx(func(repo *repository) error {
		current, err := s.savedItem(repo, itemID)
		if err != nil {
			return err
		}
		if err := repo.deleteItem(itemID); err != nil {
			return err
		}
		return repo.touchQuiz(current.QuizID)
	})
}

// ReorderItems sets the order of a quiz's items; itemIDs must name each item once.
func (s *Service) ReorderItems(quizID int64, itemIDs []int64) error {
	return s.inTx(func(repo *repository) error {
		if _, err := repo.getSavedQuiz(quizID); err != nil {
			return err
		}
		items, err := repo.listItems(quizID)
		if err != nil {
			return err
		}
		if !sameItems(items, itemIDs) {
			return errors.New("reorder must list every question of the quiz once")
		}
		for order, id := range itemIDs {
			if err := repo.setItemOrder(id, order); err != nil {
				return err
			}
		}
		return repo.touchQuiz(quizID)
	})
}

func sameItems(items []Item, ids []int64) bool {
	if len(items) != len(ids) {
		return false
	}
	want := make(map[int64]bool, len(items))
	for _, item := range items {
		want[item.ID] = true
	}
	for _, id := range ids {
		if !want[id] {
			return false
		}
		delete(want, id)
	}
	return true
}

func (s *Service) savedItem(repo *repository, itemID int64) (Item, error) {
	item, err := repo.getItem(itemID)
	if err != nil {
		return Item{}, err
	}
	if _, err := repo.getSavedQuiz(item.QuizID); err != nil {
		return Item{}, ErrItemNotFound
	}
	return item, nil
}

// CreateDraftOn stores a generated quiz as a draft in the captured workspace
// db. Items are checked again with NormalizeItem; the draft needs at least one.
func (s *Service) CreateDraftOn(db *sql.DB, noteID int64, title string, kind Kind, items []ItemInput) (DraftPreview, error) {
	if db == nil {
		return DraftPreview{}, errors.New("workspace not open")
	}
	if kind != KindGeneral && kind != KindENEM {
		return DraftPreview{}, fmt.Errorf("unknown quiz kind %q", kind)
	}
	title, err := normalizeTitle(title)
	if err != nil {
		return DraftPreview{}, err
	}
	if len(items) == 0 {
		return DraftPreview{}, errors.New("a quiz needs at least one question")
	}
	var preview DraftPreview
	err = inTxOn(db, func(repo *repository) error {
		quiz, err := repo.insertQuiz(noteID, title, kind, statusDraft)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		order := 0
		for _, input := range items {
			item, err := NormalizeItem(input)
			if err != nil {
				return err
			}
			// A question repeated word for word is asked once.
			key := promptKey(item.Prompt)
			if seen[key] {
				continue
			}
			seen[key] = true
			stored, err := repo.insertItem(quiz.ID, item, order)
			order++
			if err != nil {
				return err
			}
			quiz.Items = append(quiz.Items, stored)
		}
		preview = previewOf(quiz)
		return nil
	})
	return preview, err
}

// DraftPreview shows a draft again, without answers.
func (s *Service) DraftPreview(quizID int64) (DraftPreview, error) {
	repo, err := s.repo()
	if err != nil {
		return DraftPreview{}, err
	}
	row, err := repo.getQuiz(quizID)
	if err != nil {
		return DraftPreview{}, err
	}
	if row.status != statusDraft {
		return DraftPreview{}, ErrQuizNotFound
	}
	quiz := row.Quiz
	if quiz.Items, err = repo.listItems(quizID); err != nil {
		return DraftPreview{}, err
	}
	return previewOf(quiz), nil
}

// ConfirmDraft saves a draft. Confirming a quiz that is already saved returns it again.
func (s *Service) ConfirmDraft(quizID int64) (QuizSummary, error) {
	repo, err := s.repo()
	if err != nil {
		return QuizSummary{}, err
	}
	if err := repo.confirmDraft(quizID); err != nil && !errors.Is(err, ErrQuizNotFound) {
		return QuizSummary{}, err
	}
	return repo.summary(quizID)
}

// DismissDraft deletes a draft. A missing draft, or a quiz already saved, is left alone.
func (s *Service) DismissDraft(quizID int64) error {
	repo, err := s.repo()
	if err != nil {
		return err
	}
	return repo.deleteDraft(quizID)
}

// KeepDraftItem moves one question from a draft quiz into targetQuizID, or into
// a new saved quiz with the draft's title and kind when targetQuizID is 0. When
// the last question leaves the draft, the empty draft is deleted.
func (s *Service) KeepDraftItem(draftQuizID, itemID, targetQuizID int64) (QuizSummary, error) {
	var summary QuizSummary
	err := s.inTx(func(repo *repository) error {
		draft, err := repo.getQuiz(draftQuizID)
		if err != nil {
			return err
		}
		if draft.status != statusDraft {
			return ErrQuizNotFound
		}
		item, err := repo.getItem(itemID)
		if err != nil {
			return err
		}
		if item.QuizID != draftQuizID {
			return ErrItemNotFound
		}
		targetID := targetQuizID
		if targetID == 0 {
			created, err := repo.insertQuiz(draft.NoteID, draft.Title, draft.Kind, statusSaved)
			if err != nil {
				return err
			}
			targetID = created.ID
		} else {
			target, err := repo.getSavedQuiz(targetID)
			if err != nil {
				return err
			}
			if target.NoteID != draft.NoteID {
				return ErrQuizNotFound
			}
		}
		order, err := repo.nextSortOrder(targetID)
		if err != nil {
			return err
		}
		if err := repo.moveItemToQuiz(itemID, targetID, order); err != nil {
			return err
		}
		if err := repo.touchQuiz(targetID); err != nil {
			return err
		}
		remaining, err := repo.listItems(draftQuizID)
		if err != nil {
			return err
		}
		if len(remaining) == 0 {
			if err := repo.deleteDraft(draftQuizID); err != nil {
				return err
			}
		}
		summary, err = repo.summary(targetID)
		return err
	})
	return summary, err
}

// DismissDraftItem removes one question from a draft quiz and deletes the draft
// if no questions remain.
func (s *Service) DismissDraftItem(draftQuizID, itemID int64) error {
	return s.inTx(func(repo *repository) error {
		draft, err := repo.getQuiz(draftQuizID)
		if err != nil {
			return err
		}
		if draft.status != statusDraft {
			return ErrQuizNotFound
		}
		item, err := repo.getItem(itemID)
		if err != nil {
			return err
		}
		if item.QuizID != draftQuizID {
			return ErrItemNotFound
		}
		if err := repo.deleteItem(itemID); err != nil {
			return err
		}
		remaining, err := repo.listItems(draftQuizID)
		if err != nil {
			return err
		}
		if len(remaining) == 0 {
			return repo.deleteDraft(draftQuizID)
		}
		return nil
	})
}

func previewOf(quiz Quiz) DraftPreview {
	preview := DraftPreview{QuizID: quiz.ID, NoteID: quiz.NoteID, Title: quiz.Title, Kind: quiz.Kind, Items: make([]PreviewItem, len(quiz.Items))}
	for i, item := range quiz.Items {
		preview.Items[i] = PreviewItem{ID: item.ID, Type: item.Type, Prompt: item.Prompt, Alternatives: alternativeTexts(item.Alternatives), Area: item.Area, Origin: item.Origin}
	}
	return preview
}

func alternativeTexts(alternatives []Alternative) []string {
	texts := make([]string, len(alternatives))
	for i, alternative := range alternatives {
		texts[i] = alternative.Text
	}
	return texts
}
