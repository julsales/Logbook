package generalchat

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	// snippetRunes caps the message text shown for a search match.
	snippetRunes = 120
	// snippetLead is how much of it comes before the match.
	snippetLead = 40
)

// searchConversations filters the listed conversations by title, then by
// message text. The match runs in Go because SQLite folds neither accents nor
// non-ASCII case, and a local chat history is small enough to read through.
func (r *repository) searchConversations(query string) ([]Conversation, error) {
	conversations, err := r.listConversations()
	if err != nil {
		return nil, err
	}
	needle := foldText(oneLine(query))
	if needle == "" {
		return conversations, nil
	}
	snippets, err := r.messageSnippets(needle)
	if err != nil {
		return nil, err
	}
	found := []Conversation{}
	for _, conversation := range conversations {
		if strings.Contains(foldText(conversation.Title), needle) {
			found = append(found, conversation)
			continue
		}
		if snippet, ok := snippets[conversation.ID]; ok {
			conversation.Snippet = snippet
			found = append(found, conversation)
		}
	}
	return found, nil
}

// messageSnippets maps each thread with a matching message to the text around
// its first match.
func (r *repository) messageSnippets(needle string) (map[int64]string, error) {
	rows, err := r.db.Query(`SELECT thread_id, body FROM general_chat_messages ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("query general chat messages for search: %w", err)
	}
	defer rows.Close()
	snippets := map[int64]string{}
	for rows.Next() {
		var threadID int64
		var body string
		if err := rows.Scan(&threadID, &body); err != nil {
			return nil, fmt.Errorf("scan general chat message for search: %w", err)
		}
		if _, done := snippets[threadID]; done {
			continue
		}
		if snippet, ok := snippetAround(body, needle); ok {
			snippets[threadID] = snippet
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate general chat messages for search: %w", err)
	}
	return snippets, nil
}

// foldRune lowercases a letter and drops its accent. It maps one rune to one
// rune, or to nothing for a combining mark.
func foldRune(r rune) (rune, bool) {
	if unicode.Is(unicode.Mn, r) {
		return 0, false
	}
	// Only a letter plus accents loses them; other decompositions, such as a
	// Hangul syllable into its letters, stay whole.
	parts := []rune(norm.NFD.String(string(r)))
	for _, mark := range parts[1:] {
		if !unicode.Is(unicode.Mn, mark) {
			return unicode.ToLower(r), true
		}
	}
	return unicode.ToLower(parts[0]), true
}

// foldText is the form text is compared in.
func foldText(text string) string {
	var b strings.Builder
	for _, r := range text {
		if folded, ok := foldRune(r); ok {
			b.WriteRune(folded)
		}
	}
	return b.String()
}

// snippetAround returns the part of body, on one line, around the first match
// of the folded needle, with an ellipsis on each side that was cut.
func snippetAround(body, needle string) (string, bool) {
	text := []rune(oneLine(body))
	folded := make([]rune, 0, len(text))
	// origin[i] is the position in text of folded[i].
	origin := make([]int, 0, len(text))
	for i, r := range text {
		if f, ok := foldRune(r); ok {
			folded = append(folded, f)
			origin = append(origin, i)
		}
	}
	joined := string(folded)
	at := strings.Index(joined, needle)
	if at < 0 {
		return "", false
	}
	match := origin[len([]rune(joined[:at]))]
	start := max(0, min(match-snippetLead, len(text)-snippetRunes))
	end := min(len(text), start+snippetRunes)
	snippet := strings.TrimSpace(string(text[start:end]))
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(text) {
		snippet += "…"
	}
	return snippet, true
}
