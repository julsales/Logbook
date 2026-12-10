package generalchat

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const (
	// titleRunes caps a conversation title taken from its first user message.
	titleRunes = 60
	// maxTitleRunes caps a title the person typed.
	maxTitleRunes = 120
)

// listConversations returns the conversations with messages, latest activity
// first, plus the current one even while it is empty (it sorts first then).
func (r *repository) listConversations() ([]Conversation, error) {
	currentID, err := r.getOrCreateThread()
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(`
		SELECT t.id, t.created_at,
		       COALESCE((SELECT m.created_at FROM general_chat_messages m WHERE m.thread_id = t.id ORDER BY m.id DESC LIMIT 1), t.created_at),
		       (SELECT COUNT(*) FROM general_chat_messages m WHERE m.thread_id = t.id),
		       COALESCE((SELECT m.body FROM general_chat_messages m WHERE m.thread_id = t.id AND m.role = 'user' ORDER BY m.id ASC LIMIT 1), ''),
		       COALESCE((SELECT MAX(m.id) FROM general_chat_messages m WHERE m.thread_id = t.id), 0) AS last_message,
		       t.title
		FROM general_chat_threads t
		WHERE t.id = ? OR EXISTS (SELECT 1 FROM general_chat_messages m WHERE m.thread_id = t.id)
		ORDER BY last_message = 0 DESC, last_message DESC, t.id DESC`,
		currentID,
	)
	if err != nil {
		return nil, fmt.Errorf("query general chat conversations: %w", err)
	}
	defer rows.Close()
	conversations := []Conversation{}
	for rows.Next() {
		var c Conversation
		var firstMessage, customTitle string
		var lastMessage int64
		if err := rows.Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt, &c.MessageCount, &firstMessage, &lastMessage, &customTitle); err != nil {
			return nil, fmt.Errorf("scan general chat conversation: %w", err)
		}
		c.Title = customTitle
		if c.Title == "" {
			c.Title = conversationTitle(firstMessage)
		}
		c.Current = c.ID == currentID
		conversations = append(conversations, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate general chat conversations: %w", err)
	}
	return conversations, nil
}

// findConversation returns ErrNoConversation when there is no such thread.
func (r *repository) findConversation(threadID int64) error {
	var found int64
	err := r.db.QueryRow(`SELECT id FROM general_chat_threads WHERE id = ?`, threadID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoConversation
	}
	if err != nil {
		return fmt.Errorf("lookup general chat conversation: %w", err)
	}
	return nil
}

// openConversation makes the thread the current conversation.
func (r *repository) openConversation(threadID int64) error {
	if err := r.findConversation(threadID); err != nil {
		return err
	}
	if _, err := r.db.Exec(
		`UPDATE general_chat_threads SET opened_order = (SELECT COALESCE(MAX(opened_order), 0) + 1 FROM general_chat_threads) WHERE id = ?`,
		threadID,
	); err != nil {
		return fmt.Errorf("open general chat conversation: %w", err)
	}
	return nil
}

// renameConversation stores the title the person typed; an empty one brings
// back the title taken from the first message.
func (r *repository) renameConversation(threadID int64, title string) error {
	if err := r.findConversation(threadID); err != nil {
		return err
	}
	title = oneLine(title)
	if runes := []rune(title); len(runes) > maxTitleRunes {
		title = strings.TrimSpace(string(runes[:maxTitleRunes]))
	}
	if _, err := r.db.Exec(`UPDATE general_chat_threads SET title = ? WHERE id = ?`, title, threadID); err != nil {
		return fmt.Errorf("rename general chat conversation: %w", err)
	}
	return nil
}

// deleteConversation removes the thread; its messages and their citations go
// with it (ON DELETE CASCADE). Deleting the current conversation starts an
// empty one, so an older one does not take its place unasked.
func (r *repository) deleteConversation(ctx context.Context, threadID int64) error {
	if err := r.findConversation(threadID); err != nil {
		return err
	}
	currentID, err := r.getOrCreateThread()
	if err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin general chat delete: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM general_chat_threads WHERE id = ?`, threadID); err != nil {
		return fmt.Errorf("delete general chat conversation: %w", err)
	}
	if threadID == currentID {
		if _, err := (txStore{ctx: ctx, db: tx}).createThread(); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit general chat delete: %w", err)
	}
	return nil
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// conversationTitle is the first user message on one line, cut to titleRunes.
func conversationTitle(message string) string {
	title := oneLine(message)
	runes := []rune(title)
	if len(runes) <= titleRunes {
		return title
	}
	return strings.TrimSpace(string(runes[:titleRunes])) + "…"
}
