package generalchat

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"

	"logbook/internal/ai"
)

// historyMessageRunes caps each earlier message sent back to the model.
const historyMessageRunes = 1200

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
	// The newest thread is the current conversation; New chat adds one.
	err := s.db.QueryRowContext(s.ctx, `SELECT id FROM general_chat_threads ORDER BY id DESC LIMIT 1`).Scan(&threadID)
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
		`INSERT INTO general_chat_threads (created_at, updated_at) VALUES (?, ?)`,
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

// conversation returns the current thread with its rolling summary.
func (r *repository) conversation() (conversationState, error) {
	threadID, err := r.getOrCreateThread()
	if err != nil {
		return conversationState{}, err
	}
	state := conversationState{threadID: threadID}
	if err := r.db.QueryRow(
		`SELECT summary, summary_through_message_id FROM general_chat_threads WHERE id = ?`, threadID,
	).Scan(&state.summary, &state.summaryThrough); err != nil {
		return conversationState{}, fmt.Errorf("load general chat summary: %w", err)
	}
	return state, nil
}

func (r *repository) saveSummary(threadID int64, summary string, throughMessageID int64) error {
	if _, err := r.db.Exec(
		`UPDATE general_chat_threads SET summary = ?, summary_through_message_id = ?, updated_at = ? WHERE id = ?`,
		summary, throughMessageID, time.Now().UTC().Format(time.RFC3339Nano), threadID,
	); err != nil {
		return fmt.Errorf("save general chat summary: %w", err)
	}
	return nil
}

// messagesAfter returns the thread's messages newer than afterID, oldest first.
func (r *repository) messagesAfter(threadID, afterID int64) ([]storedMessage, error) {
	rows, err := r.db.Query(
		`SELECT id, role, body FROM general_chat_messages WHERE thread_id = ? AND id > ? ORDER BY id ASC`,
		threadID, afterID,
	)
	if err != nil {
		return nil, fmt.Errorf("query general chat messages: %w", err)
	}
	defer rows.Close()
	var messages []storedMessage
	for rows.Next() {
		var m storedMessage
		if err := rows.Scan(&m.id, &m.role, &m.body); err != nil {
			return nil, fmt.Errorf("scan general chat message: %w", err)
		}
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate general chat messages: %w", err)
	}
	return messages, nil
}

// recentTurns returns up to limit of the latest messages after the summary,
// oldest first. Each message is trimmed to historyMessageRunes and, newest
// first, messages are kept while their total stays within budgetRunes, so a
// long chat cannot crowd out the retrieved notes.
func (r *repository) recentTurns(state conversationState, limit, budgetRunes int) ([]ai.Turn, error) {
	rows, err := r.db.Query(
		`SELECT role, body FROM general_chat_messages WHERE thread_id = ? AND id > ? ORDER BY id DESC LIMIT ?`,
		state.threadID, state.summaryThrough, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query general chat history: %w", err)
	}
	defer rows.Close()
	var turns []ai.Turn
	used := 0
	for rows.Next() {
		var turn ai.Turn
		if err := rows.Scan(&turn.Role, &turn.Content); err != nil {
			return nil, fmt.Errorf("scan general chat history: %w", err)
		}
		turn.Content = truncateRunes(turn.Content, historyMessageRunes)
		size := len([]rune(turn.Content))
		if used+size > budgetRunes {
			break
		}
		used += size
		turns = append(turns, turn)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate general chat history: %w", err)
	}
	slices.Reverse(turns)
	return turns, nil
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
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
