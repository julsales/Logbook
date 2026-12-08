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

func (r *repository) listDue(limit int, now string) ([]DueCard, error) {
	return r.queryDue(limit, now, "")
}

// listDueForNotes is listDue narrowed to the cards of the given notes. The
// ids travel as one JSON array, so a large notebook never hits SQLite's limit
// of bound parameters.
func (r *repository) listDueForNotes(noteIDs []int64, limit int, now string) ([]DueCard, error) {
	if len(noteIDs) == 0 {
		return []DueCard{}, nil
	}
	encoded, err := json.Marshal(noteIDs)
	if err != nil {
		return nil, fmt.Errorf("encode note ids: %w", err)
	}
	return r.queryDue(limit, now, string(encoded))
}

// queryDue reads due cards, oldest due first. A non-empty noteIDsJSON keeps
// only the cards whose note is in that JSON array.
func (r *repository) queryDue(limit int, now string, noteIDsJSON string) ([]DueCard, error) {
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
ORDER BY ri.due_at ASC, ri.id ASC
LIMIT ?
`, itemTypeFlashcard, now, noteIDsJSON, noteIDsJSON, limit)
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
// no due card are absent.
func (r *repository) countDueByNote(now string) (map[int64]int, error) {
	rows, err := r.db.Query(`
SELECT ri.note_id, COUNT(*)
FROM review_items ri
INNER JOIN flashcards f ON f.id = json_extract(ri.payload_json, '$.flashcard_id')
WHERE ri.item_type = ? AND COALESCE(ri.due_at, '') <= ?
  AND ri.note_id NOT IN (SELECT id FROM notes WHERE trash_item_id IS NOT NULL)
GROUP BY ri.note_id
`, itemTypeFlashcard, now)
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
