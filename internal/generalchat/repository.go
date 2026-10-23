package generalchat

import (
	"context"
	"database/sql"
	"fmt"
	"time"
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

func (r *repository) persistTurn(ctx context.Context, mode, userBody, assistantBody string, citations []Citation) (Message, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Message{}, fmt.Errorf("begin general chat persist: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	store := txStore{ctx: ctx, db: tx}
	threadID, err := store.getOrCreateThread()
	if err != nil {
		return Message{}, err
	}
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
	err := s.db.QueryRowContext(s.ctx, `SELECT id FROM general_chat_threads ORDER BY id ASC LIMIT 1`).Scan(&threadID)
	if err == nil {
		return threadID, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup general chat thread: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(s.ctx,
		`INSERT INTO general_chat_threads (created_at, updated_at) VALUES (?, ?)`,
		now, now,
	)
	if err != nil {
		return 0, fmt.Errorf("insert general chat thread: %w", err)
	}
	threadID, err = result.LastInsertId()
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
