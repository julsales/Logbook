package quizzes

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var ErrQuizNotFound = errors.New("quiz not found")

type quizDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db quizDatabase
}

func newRepository(db quizDatabase) *repository {
	return &repository{db: db}
}

type quizRow struct {
	Quiz
	status string
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func (r *repository) insertQuiz(noteID int64, title string, kind Kind, status string) (Quiz, error) {
	stamp := now()
	result, err := r.db.Exec(
		`INSERT INTO quizzes (note_id, title, kind, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		noteID, title, string(kind), status, stamp, stamp,
	)
	if err != nil {
		return Quiz{}, fmt.Errorf("insert quiz: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Quiz{}, fmt.Errorf("resolve quiz id: %w", err)
	}
	return Quiz{ID: id, NoteID: noteID, Title: title, Kind: kind, CreatedAt: stamp, UpdatedAt: stamp, Items: []Item{}}, nil
}

func (r *repository) getQuiz(id int64) (quizRow, error) {
	var row quizRow
	var kind string
	err := r.db.QueryRow(
		`SELECT id, note_id, title, kind, status, created_at, updated_at FROM quizzes WHERE id = ?`, id,
	).Scan(&row.ID, &row.NoteID, &row.Title, &kind, &row.status, &row.CreatedAt, &row.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return quizRow{}, ErrQuizNotFound
	}
	if err != nil {
		return quizRow{}, fmt.Errorf("get quiz: %w", err)
	}
	row.Kind = Kind(kind)
	return row, nil
}

// getSavedQuiz hides drafts: a draft is reachable only through its preview.
func (r *repository) getSavedQuiz(id int64) (quizRow, error) {
	row, err := r.getQuiz(id)
	if err != nil {
		return quizRow{}, err
	}
	if row.status != statusSaved {
		return quizRow{}, ErrQuizNotFound
	}
	return row, nil
}

const summaryColumns = `q.id, q.note_id, q.title, q.kind, q.created_at, q.updated_at,
  (SELECT COUNT(*) FROM quiz_items i WHERE i.quiz_id = q.id),
  (SELECT COUNT(*) FROM quiz_items i WHERE i.quiz_id = q.id AND i.type = 'multiple_choice'),
  (SELECT COUNT(*) FROM quiz_attempts a WHERE a.quiz_id = q.id),
  COALESCE((SELECT a.score FROM quiz_attempts a WHERE a.quiz_id = q.id AND a.completed_at <> '' ORDER BY a.completed_at DESC, a.id DESC LIMIT 1), 0),
  COALESCE((SELECT a.total FROM quiz_attempts a WHERE a.quiz_id = q.id AND a.completed_at <> '' ORDER BY a.completed_at DESC, a.id DESC LIMIT 1), 0),
  COALESCE((SELECT a.completed_at FROM quiz_attempts a WHERE a.quiz_id = q.id AND a.completed_at <> '' ORDER BY a.completed_at DESC, a.id DESC LIMIT 1), '')`

func (r *repository) listSummaries(noteID int64) ([]QuizSummary, error) {
	rows, err := r.db.Query(`SELECT `+summaryColumns+` FROM quizzes q WHERE q.note_id = ? AND q.status = 'saved' ORDER BY q.created_at DESC, q.id DESC`, noteID)
	if err != nil {
		return nil, fmt.Errorf("list quizzes: %w", err)
	}
	defer rows.Close()
	out := make([]QuizSummary, 0)
	for rows.Next() {
		summary, err := scanSummary(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quizzes: %w", err)
	}
	return out, nil
}

func (r *repository) summary(id int64) (QuizSummary, error) {
	rows, err := r.db.Query(`SELECT `+summaryColumns+` FROM quizzes q WHERE q.id = ? AND q.status = 'saved'`, id)
	if err != nil {
		return QuizSummary{}, fmt.Errorf("get quiz summary: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return QuizSummary{}, fmt.Errorf("get quiz summary: %w", err)
		}
		return QuizSummary{}, ErrQuizNotFound
	}
	return scanSummary(rows)
}

func scanSummary(rows *sql.Rows) (QuizSummary, error) {
	var s QuizSummary
	var kind string
	if err := rows.Scan(&s.ID, &s.NoteID, &s.Title, &kind, &s.CreatedAt, &s.UpdatedAt, &s.ItemCount, &s.MultipleChoiceCount, &s.AttemptCount, &s.LastScore, &s.LastTotal, &s.LastCompletedAt); err != nil {
		return QuizSummary{}, fmt.Errorf("scan quiz summary: %w", err)
	}
	s.Kind = Kind(kind)
	s.TypedCount = s.ItemCount - s.MultipleChoiceCount
	return s, nil
}

func (r *repository) renameQuiz(id int64, title string) error {
	return r.execOne(`UPDATE quizzes SET title = ?, updated_at = ? WHERE id = ? AND status = 'saved'`, "rename quiz", title, now(), id)
}

func (r *repository) touchQuiz(id int64) error {
	if _, err := r.db.Exec(`UPDATE quizzes SET updated_at = ? WHERE id = ?`, now(), id); err != nil {
		return fmt.Errorf("touch quiz: %w", err)
	}
	return nil
}

func (r *repository) deleteQuiz(id int64) error {
	return r.execOne(`DELETE FROM quizzes WHERE id = ?`, "delete quiz", id)
}

// confirmDraft saves a draft. ErrQuizNotFound means it is not a draft any more.
func (r *repository) confirmDraft(id int64) error {
	return r.execOne(`UPDATE quizzes SET status = 'saved', updated_at = ? WHERE id = ? AND status = 'draft'`, "confirm quiz draft", now(), id)
}

func (r *repository) deleteDraft(id int64) error {
	if _, err := r.db.Exec(`DELETE FROM quizzes WHERE id = ? AND status = 'draft'`, id); err != nil {
		return fmt.Errorf("dismiss quiz draft: %w", err)
	}
	return nil
}

func (r *repository) execOne(query, action string, args ...any) error {
	result, err := r.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	if affected == 0 {
		return ErrQuizNotFound
	}
	return nil
}

const itemColumns = `id, quiz_id, type, prompt, alternatives, answer, explanation, enem_area, enem_origin, sort_order`

func (r *repository) insertItem(quizID int64, input ItemInput, sortOrder int) (Item, error) {
	encoded, err := encodeAlternatives(input.Alternatives)
	if err != nil {
		return Item{}, err
	}
	stamp := now()
	result, err := r.db.Exec(
		`INSERT INTO quiz_items (quiz_id, type, prompt, alternatives, answer, explanation, enem_area, enem_origin, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		quizID, string(input.Type), input.Prompt, encoded, input.Answer, input.Explanation, input.Area, input.Origin, sortOrder, stamp, stamp,
	)
	if err != nil {
		return Item{}, fmt.Errorf("insert quiz item: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Item{}, fmt.Errorf("resolve quiz item id: %w", err)
	}
	return itemFromInput(id, quizID, input, sortOrder), nil
}

func (r *repository) nextSortOrder(quizID int64) (int, error) {
	var next int
	if err := r.db.QueryRow(`SELECT COALESCE(MAX(sort_order) + 1, 0) FROM quiz_items WHERE quiz_id = ?`, quizID).Scan(&next); err != nil {
		return 0, fmt.Errorf("next quiz item order: %w", err)
	}
	return next, nil
}

func (r *repository) listItems(quizID int64) ([]Item, error) {
	rows, err := r.db.Query(`SELECT `+itemColumns+` FROM quiz_items WHERE quiz_id = ? ORDER BY sort_order ASC, id ASC`, quizID)
	if err != nil {
		return nil, fmt.Errorf("list quiz items: %w", err)
	}
	defer rows.Close()
	items := make([]Item, 0)
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate quiz items: %w", err)
	}
	return items, nil
}

func (r *repository) getItem(id int64) (Item, error) {
	rows, err := r.db.Query(`SELECT `+itemColumns+` FROM quiz_items WHERE id = ?`, id)
	if err != nil {
		return Item{}, fmt.Errorf("get quiz item: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return Item{}, fmt.Errorf("get quiz item: %w", err)
		}
		return Item{}, ErrItemNotFound
	}
	return scanItem(rows)
}

func scanItem(rows *sql.Rows) (Item, error) {
	var item Item
	var itemType, alternatives string
	if err := rows.Scan(&item.ID, &item.QuizID, &itemType, &item.Prompt, &alternatives, &item.Answer, &item.Explanation, &item.Area, &item.Origin, &item.SortOrder); err != nil {
		return Item{}, fmt.Errorf("scan quiz item: %w", err)
	}
	item.Type = ItemType(itemType)
	decoded, err := decodeAlternatives(alternatives)
	if err != nil {
		return Item{}, err
	}
	item.Alternatives = decoded
	return item, nil
}

func (r *repository) updateItem(id int64, input ItemInput) error {
	encoded, err := encodeAlternatives(input.Alternatives)
	if err != nil {
		return err
	}
	result, err := r.db.Exec(
		`UPDATE quiz_items SET type = ?, prompt = ?, alternatives = ?, answer = ?, explanation = ?, enem_area = ?, updated_at = ? WHERE id = ?`,
		string(input.Type), input.Prompt, encoded, input.Answer, input.Explanation, input.Area, now(), id,
	)
	if err != nil {
		return fmt.Errorf("update quiz item: %w", err)
	}
	if affected, err := result.RowsAffected(); err != nil || affected == 0 {
		return ErrItemNotFound
	}
	return nil
}

func (r *repository) deleteItem(id int64) error {
	if _, err := r.db.Exec(`DELETE FROM quiz_items WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete quiz item: %w", err)
	}
	return nil
}

func (r *repository) setItemOrder(id int64, order int) error {
	if _, err := r.db.Exec(`UPDATE quiz_items SET sort_order = ? WHERE id = ?`, order, id); err != nil {
		return fmt.Errorf("reorder quiz items: %w", err)
	}
	return nil
}

func (r *repository) moveItemToQuiz(id, quizID int64, sortOrder int) error {
	result, err := r.db.Exec(
		`UPDATE quiz_items SET quiz_id = ?, sort_order = ?, updated_at = ? WHERE id = ?`,
		quizID, sortOrder, now(), id,
	)
	if err != nil {
		return fmt.Errorf("move quiz item: %w", err)
	}
	if affected, err := result.RowsAffected(); err != nil || affected == 0 {
		return ErrItemNotFound
	}
	return nil
}

func itemFromInput(id, quizID int64, input ItemInput, sortOrder int) Item {
	alternatives := input.Alternatives
	if alternatives == nil {
		alternatives = []Alternative{}
	}
	return Item{ID: id, QuizID: quizID, Type: input.Type, Prompt: input.Prompt, Alternatives: alternatives, Answer: input.Answer, Explanation: input.Explanation, Area: input.Area, Origin: input.Origin, SortOrder: sortOrder}
}

func encodeAlternatives(alternatives []Alternative) (string, error) {
	if alternatives == nil {
		alternatives = []Alternative{}
	}
	encoded, err := json.Marshal(alternatives)
	if err != nil {
		return "", fmt.Errorf("encode quiz alternatives: %w", err)
	}
	return string(encoded), nil
}

func decodeAlternatives(encoded string) ([]Alternative, error) {
	alternatives := []Alternative{}
	if encoded == "" {
		return alternatives, nil
	}
	if err := json.Unmarshal([]byte(encoded), &alternatives); err != nil {
		return nil, fmt.Errorf("decode quiz alternatives: %w", err)
	}
	return alternatives, nil
}
