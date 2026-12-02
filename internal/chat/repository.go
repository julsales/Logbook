package chat

import (
	"database/sql"
	"fmt"
	"time"

	"logbook/internal/chatmemory"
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
	if _, err := r.db.Exec(
		`INSERT OR IGNORE INTO chat_threads (note_id, created_at, updated_at) VALUES (?, ?, ?)`,
		noteID, now, now,
	); err != nil {
		return 0, fmt.Errorf("insert chat thread: %w", err)
	}

	// Re-select so concurrent creators (UNIQUE note_id) still resolve the winning row.
	if err := r.db.QueryRow(`SELECT id FROM chat_threads WHERE note_id = ?`, noteID).Scan(&threadID); err != nil {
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
	if _, err := r.db.Exec(`UPDATE chat_threads SET updated_at = ? WHERE id = ?`, now, threadID); err != nil {
		return Message{}, fmt.Errorf("touch chat thread: %w", err)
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

// persistExchange writes the user and assistant messages atomically for one note thread.
func (r *repository) persistExchange(db *sql.DB, noteID int64, mode, userBody, assistantBody string) (Message, error) {
	tx, err := db.Begin()
	if err != nil {
		return Message{}, fmt.Errorf("begin chat persist: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	txRepo := newRepository(tx)
	threadID, err := txRepo.getOrCreateThread(noteID)
	if err != nil {
		return Message{}, err
	}
	if _, err := txRepo.insertMessage(threadID, "user", mode, userBody); err != nil {
		return Message{}, err
	}
	assistant, err := txRepo.insertMessage(threadID, "assistant", mode, assistantBody)
	if err != nil {
		return Message{}, err
	}
	if err := tx.Commit(); err != nil {
		return Message{}, fmt.Errorf("commit chat persist: %w", err)
	}
	return assistant, nil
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

// noteThread is the chatmemory.Store of one note's chat thread.
type noteThread struct {
	db     threadDatabase
	noteID int64
}

// State returns the note's thread with its rolling summary, or a zero state
// when the note has no chat yet (the thread is created with its first
// exchange).
func (n noteThread) State() (chatmemory.State, error) {
	var state chatmemory.State
	err := n.db.QueryRow(
		`SELECT id, summary, summary_through_message_id FROM chat_threads WHERE note_id = ?`, n.noteID,
	).Scan(&state.ThreadID, &state.Summary, &state.SummaryThrough)
	if err == sql.ErrNoRows {
		return chatmemory.State{}, nil
	}
	if err != nil {
		return chatmemory.State{}, fmt.Errorf("load chat summary: %w", err)
	}
	return state, nil
}

// MessagesAfter returns the thread's messages newer than afterID, oldest first.
func (n noteThread) MessagesAfter(threadID, afterID int64) ([]chatmemory.Message, error) {
	rows, err := n.db.Query(
		`SELECT id, role, body FROM chat_messages WHERE thread_id = ? AND id > ? ORDER BY id ASC`,
		threadID, afterID,
	)
	if err != nil {
		return nil, fmt.Errorf("query chat history: %w", err)
	}
	defer rows.Close()
	var messages []chatmemory.Message
	for rows.Next() {
		var m chatmemory.Message
		if err := rows.Scan(&m.ID, &m.Role, &m.Body); err != nil {
			return nil, fmt.Errorf("scan chat history: %w", err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chat history: %w", err)
	}
	return messages, nil
}

func (n noteThread) SaveSummary(threadID int64, summary string, throughMessageID int64) error {
	if _, err := n.db.Exec(
		`UPDATE chat_threads SET summary = ?, summary_through_message_id = ?, updated_at = ? WHERE id = ?`,
		summary, throughMessageID, time.Now().UTC().Format(time.RFC3339Nano), threadID,
	); err != nil {
		return fmt.Errorf("save chat summary: %w", err)
	}
	return nil
}
