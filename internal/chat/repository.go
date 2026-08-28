package chat

import (
	"database/sql"
	"fmt"
	"time"
)

type threadDatabase interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

type repository struct {
	db threadDatabase
}

func newRepository(db threadDatabase) *repository {
	return &repository{db: db}
}

func (r *repository) getOrCreateThread(noteID int64) (int64, error) {
	var threadID int64
	err := r.db.QueryRow(`SELECT id FROM chat_threads WHERE note_id = ?`, noteID).Scan(&threadID)
	if err == nil {
		return threadID, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup chat thread: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`INSERT INTO chat_threads (note_id, created_at, updated_at) VALUES (?, ?, ?)`,
		noteID, now, now,
	)
	if err != nil {
		return 0, fmt.Errorf("insert chat thread: %w", err)
	}
	threadID, err = result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("resolve chat thread id: %w", err)
	}
	return threadID, nil
}

func (r *repository) insertMessage(threadID int64, role, mode, body string) (Message, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := r.db.Exec(
		`INSERT INTO chat_messages (thread_id, role, mode, body, created_at) VALUES (?, ?, ?, ?, ?)`,
		threadID, role, mode, body, now,
	)
	if err != nil {
		return Message{}, fmt.Errorf("insert chat message: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Message{}, fmt.Errorf("resolve chat message id: %w", err)
	}
	return Message{
		ID:        id,
		ThreadID:  threadID,
		Role:      role,
		Mode:      mode,
		Body:      body,
		CreatedAt: now,
	}, nil
}

func (r *repository) listMessages(noteID int64) ([]Message, error) {
	var threadID int64
	err := r.db.QueryRow(`SELECT id FROM chat_threads WHERE note_id = ?`, noteID).Scan(&threadID)
	if err == sql.ErrNoRows {
		return []Message{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lookup chat thread: %w", err)
	}

	rows, err := r.db.Query(
		`SELECT id, thread_id, role, mode, body, created_at FROM chat_messages WHERE thread_id = ? ORDER BY id ASC`,
		threadID,
	)
	if err != nil {
		return nil, fmt.Errorf("query chat messages: %w", err)
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var msg Message
		if err := rows.Scan(&msg.ID, &msg.ThreadID, &msg.Role, &msg.Mode, &msg.Body, &msg.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan chat message: %w", err)
		}
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chat messages: %w", err)
	}
	if messages == nil {
		return []Message{}, nil
	}
	return messages, nil
}
