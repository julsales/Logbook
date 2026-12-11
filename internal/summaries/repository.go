package summaries

import (
	"database/sql"
	"fmt"
	"time"
)

type summaryDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db summaryDatabase
}

func newRepository(db summaryDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) getLatest(noteID int64) (Summary, bool, error) {
	var summary Summary
	err := r.db.QueryRow(
		`SELECT id, note_id, scope, markdown, source_hash, created_at, updated_at
		 FROM note_summaries
		 WHERE note_id = ?
		 ORDER BY updated_at DESC, id DESC
		 LIMIT 1`,
		noteID,
	).Scan(&summary.ID, &summary.NoteID, &summary.Scope, &summary.Markdown, &summary.SourceHash, &summary.CreatedAt, &summary.UpdatedAt)
	if err == sql.ErrNoRows {
		return Summary{}, false, nil
	}
	if err != nil {
		return Summary{}, false, fmt.Errorf("get note summary: %w", err)
	}
	return summary, true, nil
}

func (r *repository) getByID(id int64) (Summary, bool, error) {
	var summary Summary
	err := r.db.QueryRow(
		`SELECT id, note_id, scope, markdown, source_hash, created_at, updated_at
		 FROM note_summaries
		 WHERE id = ?`,
		id,
	).Scan(&summary.ID, &summary.NoteID, &summary.Scope, &summary.Markdown, &summary.SourceHash, &summary.CreatedAt, &summary.UpdatedAt)
	if err == sql.ErrNoRows {
		return Summary{}, false, nil
	}
	if err != nil {
		return Summary{}, false, fmt.Errorf("get summary: %w", err)
	}
	return summary, true, nil
}

func (r *repository) list(noteID int64) ([]Summary, error) {
	rows, err := r.db.Query(
		`SELECT id, note_id, scope, markdown, source_hash, created_at, updated_at
		 FROM note_summaries
		 WHERE note_id = ?
		 ORDER BY updated_at DESC, id DESC`,
		noteID,
	)
	if err != nil {
		return nil, fmt.Errorf("list note summaries: %w", err)
	}
	defer rows.Close()

	summaries := make([]Summary, 0)
	for rows.Next() {
		var s Summary
		if err := rows.Scan(&s.ID, &s.NoteID, &s.Scope, &s.Markdown, &s.SourceHash, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan note summary: %w", err)
		}
		summaries = append(summaries, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate note summaries: %w", err)
	}
	return summaries, nil
}

func (r *repository) insert(noteID int64, scope, markdown, sourceHash string) (Summary, error) {
	if scope == "" {
		scope = ScopeNote
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`INSERT INTO note_summaries (note_id, scope, markdown, source_hash, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		noteID, scope, markdown, sourceHash, now, now,
	)
	if err != nil {
		return Summary{}, fmt.Errorf("insert note summary: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Summary{}, fmt.Errorf("resolve note summary id: %w", err)
	}
	return Summary{
		ID:         id,
		NoteID:     noteID,
		Scope:      scope,
		Markdown:   markdown,
		SourceHash: sourceHash,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func (r *repository) deleteByID(id int64) error {
	if _, err := r.db.Exec(`DELETE FROM note_summaries WHERE id = ?`, id); err != nil {
		return fmt.Errorf("delete summary: %w", err)
	}
	return nil
}

func (r *repository) deleteAll(noteID int64) error {
	if _, err := r.db.Exec(`DELETE FROM note_summaries WHERE note_id = ?`, noteID); err != nil {
		return fmt.Errorf("delete summary: %w", err)
	}
	return nil
}

func (r *repository) updateByID(id int64, markdown string) (Summary, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`UPDATE note_summaries SET markdown = ?, updated_at = ? WHERE id = ?`,
		markdown, now, id,
	)
	if err != nil {
		return Summary{}, fmt.Errorf("update note summary: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return Summary{}, fmt.Errorf("resolve note summary update: %w", err)
	}
	if rows == 0 {
		return Summary{}, fmt.Errorf("note summary not found")
	}
	summary, found, err := r.getByID(id)
	if err != nil {
		return Summary{}, err
	}
	if !found {
		return Summary{}, fmt.Errorf("note summary not found")
	}
	return summary, nil
}
