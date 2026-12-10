package review

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

const itemTypeFlashcard = "flashcard"

type reviewDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db reviewDatabase
}

func newRepository(db reviewDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) createForFlashcard(noteID, flashcardID int64, payload string, dueAt string) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`INSERT INTO review_items (note_id, item_type, payload_json, due_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		noteID, itemTypeFlashcard, payload, dueAt, now, now,
	)
	if err != nil {
		return 0, fmt.Errorf("insert review item: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("resolve review item id: %w", err)
	}
	return id, nil
}

func (r *repository) deleteForFlashcard(flashcardID int64) error {
	if _, err := r.db.Exec(
		`DELETE FROM review_items WHERE item_type = ? AND json_extract(payload_json, '$.flashcard_id') = ?`,
		itemTypeFlashcard, flashcardID,
	); err != nil {
		return fmt.Errorf("delete review item for flashcard: %w", err)
	}
	return nil
}

func (r *repository) get(id int64) (Item, error) {
	var item Item
	err := r.db.QueryRow(
		`SELECT id, note_id, item_type, payload_json, COALESCE(due_at, ''), created_at, updated_at FROM review_items WHERE id = ?`,
		id,
	).Scan(&item.ID, &item.NoteID, &item.ItemType, &item.PayloadJSON, &item.DueAt, &item.CreatedAt, &item.UpdatedAt)
	if err == sql.ErrNoRows {
		return Item{}, ErrReviewItemNotFound
	}
	if err != nil {
		return Item{}, fmt.Errorf("get review item: %w", err)
	}
	payload, err := decodePayload(item.PayloadJSON)
	if err != nil {
		return Item{}, err
	}
	item.FlashcardID = payload.FlashcardID
	item.State = payload.Card.State
	return item, nil
}

func (r *repository) updatePayloadAndDue(id int64, payload string, dueAt string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(
		`UPDATE review_items SET payload_json = ?, due_at = ?, updated_at = ? WHERE id = ?`,
		payload, dueAt, now, id,
	); err != nil {
		return fmt.Errorf("update review item: %w", err)
	}
	return nil
}

func (r *repository) insertLog(reviewItemID int64, result string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := r.db.Exec(
		`INSERT INTO review_logs (review_item_id, result, reviewed_at) VALUES (?, ?, ?)`,
		reviewItemID, result, now,
	); err != nil {
		return fmt.Errorf("insert review log: %w", err)
	}
	return nil
}

func (r *repository) listDue(limit int, now string, leftOut []int64) ([]DueCard, error) {
	excluded, err := idArray(leftOut)
	if err != nil {
		return nil, err
	}
	return r.queryDue(limit, now, "", excluded)
}

// listDueForNotes reads the due cards of the given notes, whether or not they
// are left out of the general queue.
func (r *repository) listDueForNotes(noteIDs []int64, limit int, now string) ([]DueCard, error) {
	if len(noteIDs) == 0 {
		return []DueCard{}, nil
	}
	only, err := idArray(noteIDs)
	if err != nil {
		return nil, err
	}
	return r.queryDue(limit, now, only, "[]")
}

// idArray encodes note ids as one JSON array, so a large notebook never hits
// SQLite's limit of bound parameters.
func idArray(ids []int64) (string, error) {
	if len(ids) == 0 {
		return "[]", nil
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return "", fmt.Errorf("encode note ids: %w", err)
	}
	return string(encoded), nil
}

func (r *repository) setNoteOutOfReview(noteID int64, out bool) error {
	result, err := r.db.Exec(`UPDATE notes SET out_of_review = ? WHERE id = ?`, out, noteID)
	if err != nil {
		return fmt.Errorf("store note review choice: %w", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("store note review choice: %w", err)
	}
	if changed == 0 {
		return ErrNoteNotFound
	}
	return nil
}

func (r *repository) noteOutOfReview(noteID int64) (bool, error) {
	var out bool
	err := r.db.QueryRow(`SELECT out_of_review FROM notes WHERE id = ?`, noteID).Scan(&out)
	if err == sql.ErrNoRows {
		return false, ErrNoteNotFound
	}
	if err != nil {
		return false, fmt.Errorf("read note review choice: %w", err)
	}
	return out, nil
}

func (r *repository) listNotesOutOfReview() ([]int64, error) {
	rows, err := r.db.Query(`SELECT id FROM notes WHERE out_of_review = 1 AND trash_item_id IS NULL ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list notes out of review: %w", err)
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan note out of review: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notes out of review: %w", err)
	}
	return ids, nil
}

// queryDue reads due cards, oldest due first. A non-empty onlyJSON keeps only
// the cards whose note is in that JSON array; the notes of excludedJSON are
// skipped.
func (r *repository) queryDue(limit int, now string, onlyJSON string, excludedJSON string) ([]DueCard, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.Query(`
SELECT ri.id, f.id, ri.note_id, f.front, f.back, COALESCE(ri.due_at, ''), json_extract(ri.payload_json, '$.card.State')
FROM review_items ri
INNER JOIN flashcards f ON f.id = json_extract(ri.payload_json, '$.flashcard_id')
WHERE ri.item_type = ? AND COALESCE(ri.due_at, '') <= ?
  AND (? = '' OR ri.note_id IN (SELECT value FROM json_each(?)))
  AND ri.note_id NOT IN (SELECT id FROM notes WHERE trash_item_id IS NOT NULL)
  AND ri.note_id NOT IN (SELECT value FROM json_each(?))
  AND (? != '' OR ri.note_id NOT IN (SELECT id FROM notes WHERE out_of_review = 1))
ORDER BY ri.due_at ASC, ri.id ASC
LIMIT ?
`, itemTypeFlashcard, now, onlyJSON, onlyJSON, excludedJSON, onlyJSON, limit)
	if err != nil {
		return nil, fmt.Errorf("list due cards: %w", err)
	}
	defer rows.Close()

	cards := make([]DueCard, 0)
	for rows.Next() {
		var card DueCard
		var stateRaw int
		if err := rows.Scan(&card.ReviewItemID, &card.FlashcardID, &card.NoteID, &card.Front, &card.Back, &card.DueAt, &stateRaw); err != nil {
			return nil, fmt.Errorf("scan due card: %w", err)
		}
		card.State = stateName(fsrs.State(stateRaw))
		cards = append(cards, card)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due cards: %w", err)
	}
	return cards, nil
}

// countDueByNote counts every due card per note, with no limit. Notes with
// no due card, and the excluded ones, are absent.
func (r *repository) countDueByNote(now string, leftOut []int64) (map[int64]int, error) {
	excluded, err := idArray(leftOut)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(`
SELECT ri.note_id, COUNT(*)
FROM review_items ri
INNER JOIN flashcards f ON f.id = json_extract(ri.payload_json, '$.flashcard_id')
WHERE ri.item_type = ? AND COALESCE(ri.due_at, '') <= ?
  AND ri.note_id NOT IN (SELECT id FROM notes WHERE trash_item_id IS NOT NULL OR out_of_review = 1)
  AND ri.note_id NOT IN (SELECT value FROM json_each(?))
GROUP BY ri.note_id
`, itemTypeFlashcard, now, excluded)
	if err != nil {
		return nil, fmt.Errorf("count due cards: %w", err)
	}
	defer rows.Close()

	counts := map[int64]int{}
	for rows.Next() {
		var noteID int64
		var count int
		if err := rows.Scan(&noteID, &count); err != nil {
			return nil, fmt.Errorf("scan due count: %w", err)
		}
		counts[noteID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due counts: %w", err)
	}
	return counts, nil
}

func (r *repository) listHistoryForNote(noteID int64) ([]HistoryEntry, error) {
	rows, err := r.db.Query(`
SELECT rl.id, rl.review_item_id, f.id, f.front, rl.result, rl.reviewed_at, f.enem_area
FROM review_logs rl
INNER JOIN review_items ri ON ri.id = rl.review_item_id
INNER JOIN flashcards f ON f.id = json_extract(ri.payload_json, '$.flashcard_id')
WHERE ri.note_id = ?
ORDER BY rl.reviewed_at DESC, rl.id DESC
`, noteID)
	if err != nil {
		return nil, fmt.Errorf("list review history: %w", err)
	}
	defer rows.Close()

	entries := make([]HistoryEntry, 0)
	for rows.Next() {
		var entry HistoryEntry
		if err := rows.Scan(&entry.ID, &entry.ReviewItemID, &entry.FlashcardID, &entry.Front, &entry.Result, &entry.ReviewedAt, &entry.Area); err != nil {
			return nil, fmt.Errorf("scan review history: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review history: %w", err)
	}
	return entries, nil
}
