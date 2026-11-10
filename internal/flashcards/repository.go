package flashcards

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type flashcardDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db flashcardDatabase
}

func newRepository(db flashcardDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) create(noteID int64, draft CardDraft, sortOrder int) (Flashcard, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`INSERT INTO flashcards (note_id, front, back, sort_order, created_at, updated_at, enem_area, enem_base_question_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		noteID, draft.Front, draft.Back, sortOrder, now, now, draft.ENEMArea, draft.ENEMBaseQuestionID,
	)
	if err != nil {
		return Flashcard{}, fmt.Errorf("insert flashcard: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Flashcard{}, fmt.Errorf("resolve flashcard id: %w", err)
	}
	return Flashcard{
		ID:                 id,
		NoteID:             noteID,
		Front:              draft.Front,
		Back:               draft.Back,
		SortOrder:          sortOrder,
		CreatedAt:          now,
		UpdatedAt:          now,
		ENEMArea:           draft.ENEMArea,
		ENEMBaseQuestionID: draft.ENEMBaseQuestionID,
	}, nil
}

func (r *repository) update(id int64, front string, back string) (Flashcard, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(
		`UPDATE flashcards SET front = ?, back = ?, updated_at = ? WHERE id = ?`,
		front, back, now, id,
	); err != nil {
		return Flashcard{}, fmt.Errorf("update flashcard: %w", err)
	}
	return r.get(id)
}

func (r *repository) delete(id int64) error {
	if _, err := r.db.Exec(`DELETE FROM flashcards WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete flashcard: %w", err)
	}
	return nil
}

func (r *repository) get(id int64) (Flashcard, error) {
	var card Flashcard
	err := r.db.QueryRow(
		`SELECT id, note_id, front, back, sort_order, created_at, updated_at, enem_area, enem_base_question_id FROM flashcards WHERE id = ?`,
		id,
	).Scan(&card.ID, &card.NoteID, &card.Front, &card.Back, &card.SortOrder, &card.CreatedAt, &card.UpdatedAt, &card.ENEMArea, &card.ENEMBaseQuestionID)
	if err == sql.ErrNoRows {
		return Flashcard{}, fmt.Errorf("flashcard not found")
	}
	if err != nil {
		return Flashcard{}, fmt.Errorf("get flashcard: %w", err)
	}
	return card, nil
}

func (r *repository) listByNote(noteID int64) ([]Flashcard, error) {
	rows, err := r.db.Query(
		`SELECT id, note_id, front, back, sort_order, created_at, updated_at, enem_area, enem_base_question_id FROM flashcards WHERE note_id = ? ORDER BY sort_order ASC, id ASC`,
		noteID,
	)
	if err != nil {
		return nil, fmt.Errorf("list flashcards: %w", err)
	}
	defer rows.Close()

	cards := make([]Flashcard, 0)
	for rows.Next() {
		var card Flashcard
		if err := rows.Scan(&card.ID, &card.NoteID, &card.Front, &card.Back, &card.SortOrder, &card.CreatedAt, &card.UpdatedAt, &card.ENEMArea, &card.ENEMBaseQuestionID); err != nil {
			return nil, fmt.Errorf("scan flashcard: %w", err)
		}
		cards = append(cards, card)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate flashcards: %w", err)
	}
	return cards, nil
}

func (r *repository) nextSortOrder(noteID int64) (int, error) {
	var max sql.NullInt64
	if err := r.db.QueryRow(`SELECT MAX(sort_order) FROM flashcards WHERE note_id = ?`, noteID).Scan(&max); err != nil {
		return 0, fmt.Errorf("next sort order: %w", err)
	}
	if !max.Valid {
		return 0, nil
	}
	return int(max.Int64) + 1, nil
}

func (r *repository) reorder(noteID int64, orderedIDs []int64) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for index, id := range orderedIDs {
		if _, err := r.db.Exec(
			`UPDATE flashcards SET sort_order = ?, updated_at = ? WHERE id = ? AND note_id = ?`,
			index, now, id, noteID,
		); err != nil {
			return fmt.Errorf("reorder flashcard %d: %w", id, err)
		}
	}
	return nil
}

func normalizeText(value string) string {
	return strings.TrimSpace(value)
}
