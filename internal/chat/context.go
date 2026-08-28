package chat

import (
	"strings"

	"logbook/internal/notes"
)

// SurroundWindowRunes is the maximum runes included on each side of a selection
// when building note-scoped chat context. Content beyond this window is omitted.
const SurroundWindowRunes = 400

// Context is the note-scoped document payload for later Completer calls.
type Context struct {
	NoteID   int64
	Document string // raw text; ChatClient wraps with BEGIN_UNTRUSTED_DOCUMENT
}

// Build constructs chat context from a single note and optional editor selection.
// Only the provided note contributes to Document; unrelated notes are never included.
func Build(note notes.Note, selection string) Context {
	selection = strings.TrimSpace(selection)
	document := note.BodyMarkdown
	if selection != "" {
		document = selectionDocument(note.BodyMarkdown, selection)
	}
	return Context{
		NoteID:   note.ID,
		Document: document,
	}
}

func selectionDocument(body, selection string) string {
	bodyRunes := []rune(body)
	selectionRunes := []rune(selection)
	if len(selectionRunes) == 0 {
		return selection
	}

	start := indexRunes(bodyRunes, selectionRunes)
	if start < 0 {
		return selection
	}
	end := start + len(selectionRunes)

	windowStart := start - SurroundWindowRunes
	if windowStart < 0 {
		windowStart = 0
	}
	windowEnd := end + SurroundWindowRunes
	if windowEnd > len(bodyRunes) {
		windowEnd = len(bodyRunes)
	}

	return string(bodyRunes[windowStart:windowEnd])
}

func indexRunes(haystack, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return -1
	}
	for i := 0; i <= len(haystack)-len(needle); i++ {
		if runesEqual(haystack[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

func runesEqual(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
