package generalchat

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"logbook/internal/chatmemory"
)

type chatDatabase interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type repository struct {
	db *sql.DB
}

func newRepository(db *sql.DB) *repository {
	return &repository{db: db}
}

// persistTurn stores the exchange in threadID, the thread the send read its
// memory from, even if another conversation was opened meanwhile.
func (r *repository) persistTurn(ctx context.Context, threadID int64, mode, userBody, assistantBody string, citations []Citation) (Message, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Message{}, fmt.Errorf("begin general chat persist: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	store := txStore{ctx: ctx, db: tx}
	if _, err := store.insertMessage(threadID, "user", mode, userBody); err != nil {
		return Message{}, err
	}
	assistant, err := store.insertMessage(threadID, "assistant", mode, assistantBody)
	if err != nil {
		return Message{}, err
	}
	if err := store.insertCitations(assistant.ID, citations); err != nil {
		return Message{}, err
	}
	if err := tx.Commit(); err != nil {
		return Message{}, fmt.Errorf("commit general chat persist: %w", err)
	}
	assistant.Citations = citations
	return assistant, nil
}

type txStore struct {
	ctx context.Context
	db  chatDatabase
}

func (r *repository) getOrCreateThread() (int64, error) {
	return txStore{ctx: context.Background(), db: r.db}.getOrCreateThread()
}

func (s txStore) getOrCreateThread() (int64, error) {
	var threadID int64
	// The current conversation is the one opened or created last (ADR 0041).
	err := s.db.QueryRowContext(s.ctx, `SELECT id FROM general_chat_threads ORDER BY opened_order DESC, id DESC LIMIT 1`).Scan(&threadID)
	if err == nil {
		return threadID, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup general chat thread: %w", err)
	}
	return s.createThread()
}

func (r *repository) createThread() error {
	_, err := txStore{ctx: context.Background(), db: r.db}.createThread()
	return err
}

func (s txStore) createThread() (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(s.ctx,
		`INSERT INTO general_chat_threads (created_at, updated_at, opened_order)
		 VALUES (?, ?, (SELECT COALESCE(MAX(opened_order), 0) + 1 FROM general_chat_threads))`,
		now, now,
	)
	if err != nil {
		return 0, fmt.Errorf("insert general chat thread: %w", err)
	}
	threadID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("resolve general chat thread id: %w", err)
	}
	return threadID, nil
}

func (s txStore) insertMessage(threadID int64, role, mode, body string) (Message, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(s.ctx,
		`INSERT INTO general_chat_messages (thread_id, role, mode, body, created_at) VALUES (?, ?, ?, ?, ?)`,
		threadID, role, mode, body, now,
	)
	if err != nil {
		return Message{}, fmt.Errorf("insert general chat message: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Message{}, fmt.Errorf("resolve general chat message id: %w", err)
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

func (s txStore) insertCitations(messageID int64, citations []Citation) error {
	for _, citation := range citations {
		if _, err := s.db.ExecContext(s.ctx,
			`INSERT INTO general_chat_citations (message_id, source_kind, source_id, chunk_id, title)
			 VALUES (?, ?, ?, ?, ?)`,
			messageID, citation.SourceKind, citation.SourceID, s.nullableChunkID(citation.ChunkID), citation.Title,
		); err != nil {
			return fmt.Errorf("insert general chat citation: %w", err)
		}
	}
	return nil
}

func (s txStore) nullableChunkID(chunkID int64) any {
	if chunkID == 0 {
		return nil
	}
	var found int64
	if err := s.db.QueryRowContext(s.ctx, `SELECT id FROM rag_chunks WHERE id = ?`, chunkID).Scan(&found); err != nil {
		return nil
	}
	return found
}

func (r *repository) listMessages() ([]Message, error) {
	threadID, err := r.getOrCreateThread()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(
		`SELECT id, thread_id, role, mode, body, created_at FROM general_chat_messages WHERE thread_id = ? ORDER BY id ASC`,
		threadID,
	)
	if err != nil {
		return nil, fmt.Errorf("query general chat messages: %w", err)
	}
	defer rows.Close()

	var messages []Message
	indexByID := map[int64]int{}
	for rows.Next() {
		var msg Message
		if err := rows.Scan(&msg.ID, &msg.ThreadID, &msg.Role, &msg.Mode, &msg.Body, &msg.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan general chat message: %w", err)
		}
		indexByID[msg.ID] = len(messages)
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate general chat messages: %w", err)
	}

	citeRows, err := r.db.Query(
		`SELECT c.message_id, c.source_kind, c.source_id, c.chunk_id, c.title
		 FROM general_chat_citations c
		 JOIN general_chat_messages m ON m.id = c.message_id
		 WHERE m.thread_id = ?
		 ORDER BY c.id ASC`,
		threadID,
	)
	if err != nil {
		return nil, fmt.Errorf("query general chat citations: %w", err)
	}
	defer citeRows.Close()

	for citeRows.Next() {
		var citation Citation
		var messageID int64
		var chunkID sql.NullInt64
		if err := citeRows.Scan(&messageID, &citation.SourceKind, &citation.SourceID, &chunkID, &citation.Title); err != nil {
			return nil, fmt.Errorf("scan general chat citation: %w", err)
		}
		if chunkID.Valid {
			citation.ChunkID = chunkID.Int64
		}
		idx, ok := indexByID[messageID]
		if !ok {
			continue
		}
		messages[idx].Citations = append(messages[idx].Citations, citation)
	}
	if err := citeRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate general chat citations: %w", err)
	}
	if messages == nil {
		return []Message{}, nil
	}
	return messages, nil
}

// State returns the current thread with its rolling summary.
func (r *repository) State() (chatmemory.State, error) {
	threadID, err := r.getOrCreateThread()
	if err != nil {
		return chatmemory.State{}, err
	}
	state := chatmemory.State{ThreadID: threadID}
	if err := r.db.QueryRow(
		`SELECT summary, summary_through_message_id FROM general_chat_threads WHERE id = ?`, threadID,
	).Scan(&state.Summary, &state.SummaryThrough); err != nil {
		return chatmemory.State{}, fmt.Errorf("load general chat summary: %w", err)
	}
	return state, nil
}

func (r *repository) SaveSummary(threadID int64, summary string, throughMessageID int64) error {
	if _, err := r.db.Exec(
		`UPDATE general_chat_threads SET summary = ?, summary_through_message_id = ?, updated_at = ? WHERE id = ?`,
		summary, throughMessageID, time.Now().UTC().Format(time.RFC3339Nano), threadID,
	); err != nil {
		return fmt.Errorf("save general chat summary: %w", err)
	}
	return nil
}

// MessagesAfter returns the thread's messages newer than afterID, oldest first.
func (r *repository) MessagesAfter(threadID, afterID int64) ([]chatmemory.Message, error) {
	rows, err := r.db.Query(
		`SELECT id, role, body FROM general_chat_messages WHERE thread_id = ? AND id > ? ORDER BY id ASC`,
		threadID, afterID,
	)
	if err != nil {
		return nil, fmt.Errorf("query general chat messages: %w", err)
	}
	defer rows.Close()
	var messages []chatmemory.Message
	for rows.Next() {
		var m chatmemory.Message
		if err := rows.Scan(&m.ID, &m.Role, &m.Body); err != nil {
			return nil, fmt.Errorf("scan general chat message: %w", err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate general chat messages: %w", err)
	}
	return messages, nil
}

func (r *repository) getPreprompt() (string, error) {
	var value string
	err := r.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, prepromptSettingKey).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get chat preprompt: %w", err)
	}
	return value, nil
}

// lastAssistantHadCitations reports whether the newest assistant message in
// threadID cited at least one source, so short follow-ups only expand against
// earlier turns that actually grounded a note topic.
func (r *repository) lastAssistantHadCitations(threadID int64) (bool, error) {
	var exists int
	err := r.db.QueryRow(
		`SELECT EXISTS(
			SELECT 1 FROM general_chat_citations
			WHERE message_id = (
				SELECT id FROM general_chat_messages
				WHERE thread_id = ? AND role = 'assistant'
				ORDER BY id DESC LIMIT 1
			)
		)`,
		threadID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check last assistant citations: %w", err)
	}
	return exists == 1, nil
}
