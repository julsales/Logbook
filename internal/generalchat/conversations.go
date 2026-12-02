package generalchat

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// titleRunes caps a conversation title taken from its first user message.
const titleRunes = 60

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
		       COALESCE((SELECT MAX(m.id) FROM general_chat_messages m WHERE m.thread_id = t.id), 0) AS last_message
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
		var firstMessage string
		var lastMessage int64
		if err := rows.Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt, &c.MessageCount, &firstMessage, &lastMessage); err != nil {
			return nil, fmt.Errorf("scan general chat conversation: %w", err)
		}
		c.Title = conversationTitle(firstMessage)
		c.Current = c.ID == currentID
		conversations = append(conversations, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate general chat conversations: %w", err)
	}
	return conversations, nil
}

// openConversation makes the thread the current conversation.
func (r *repository) openConversation(threadID int64) error {
	var found int64
	err := r.db.QueryRow(`SELECT id FROM general_chat_threads WHERE id = ?`, threadID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoConversation
	}
	if err != nil {
		return fmt.Errorf("lookup general chat conversation: %w", err)
	}
	if _, err := r.db.Exec(
		`UPDATE general_chat_threads SET opened_order = (SELECT COALESCE(MAX(opened_order), 0) + 1 FROM general_chat_threads) WHERE id = ?`,
		threadID,
	); err != nil {
		return fmt.Errorf("open general chat conversation: %w", err)
	}
	return nil
}

// conversationTitle is the first user message on one line, cut to titleRunes.
func conversationTitle(message string) string {
	title := strings.Join(strings.Fields(message), " ")
	runes := []rune(title)
	if len(runes) <= titleRunes {
		return title
	}
	return strings.TrimSpace(string(runes[:titleRunes])) + "…"
}
