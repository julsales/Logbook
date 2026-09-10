package chat

import (
	"errors"
	"strings"

	"logbook/internal/notes"
)

// SurroundWindowRunes is the maximum runes included on each side of a selection
// when building note-scoped chat context. Content beyond this window is omitted.
const SurroundWindowRunes = 400

var (
	// ErrSelectionNotInNote is returned when selection text is not present in the note body.
	ErrSelectionNotInNote = errors.New("selection not found in note")
	// ErrAmbiguousSelection is returned when selection text occurs more than once and
	// offsets were not provided to disambiguate.
	ErrAmbiguousSelection = errors.New("selection occurs multiple times; provide Start/End offsets")
	// ErrInvalidSelectionRange is returned when Start/End offsets are out of range or inconsistent.
	ErrInvalidSelectionRange = errors.New("selection range is invalid")
)

// Context is the note-scoped document payload for later Completer calls.
type Context struct {
	NoteID   int64
	Document string // raw text; ChatClient wraps with BEGIN_UNTRUSTED_DOCUMENT
}

// Selection describes an optional editor highlight within a single note.
// When HasOffsets is true, Start and End are rune offsets into note.BodyMarkdown
// as [Start, End) and take precedence over text search.
type Selection struct {
	Text       string
	HasOffsets bool
	Start      int
	End        int
}

// Build constructs chat context from a single note and optional editor selection.
// Only the provided note contributes to Document; unrelated notes are never included.
// Non-empty selections must resolve inside the note body (via offsets or a unique text match).
func Build(note notes.Note, sel Selection) (Context, error) {
	sel.Text = strings.TrimSpace(sel.Text)
	document := note.BodyMarkdown
	if sel.Text != "" || sel.HasOffsets {
		doc, err := selectionDocument(note.BodyMarkdown, sel)
		if err != nil {
			return Context{}, err
		}
		document = doc
	}
	return Context{
		NoteID:   note.ID,
		Document: document,
	}, nil
}

func selectionDocument(body string, sel Selection) (string, error) {
	bodyRunes := []rune(body)

	start, end, err := resolveSelectionRange(bodyRunes, sel)
	if err != nil {
		return "", err
	}

	windowStart := start - SurroundWindowRunes
	if windowStart < 0 {
		windowStart = 0
	}
	windowEnd := end + SurroundWindowRunes
	if windowEnd > len(bodyRunes) {
		windowEnd = len(bodyRunes)
	}

	return string(bodyRunes[windowStart:windowEnd]), nil
}

func resolveSelectionRange(bodyRunes []rune, sel Selection) (start, end int, err error) {
	if sel.HasOffsets {
		if sel.Start < 0 || sel.End < sel.Start || sel.End > len(bodyRunes) {
			return 0, 0, ErrInvalidSelectionRange
		}
		if sel.Text != "" {
			got := string(bodyRunes[sel.Start:sel.End])
			if got != sel.Text && strings.TrimSpace(got) != sel.Text {
				return 0, 0, ErrInvalidSelectionRange
			}
		}
		return sel.Start, sel.End, nil
	}

	selectionRunes := []rune(sel.Text)
	if len(selectionRunes) == 0 {
		return 0, 0, ErrInvalidSelectionRange
	}

	matches := indexAllRunes(bodyRunes, selectionRunes)
	switch len(matches) {
	case 0:
		return 0, 0, ErrSelectionNotInNote
	case 1:
		start = matches[0]
		return start, start + len(selectionRunes), nil
	default:
		return 0, 0, ErrAmbiguousSelection
	}
}

func indexAllRunes(haystack, needle []rune) []int {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return nil
	}
	var matches []int
	for i := 0; i <= len(haystack)-len(needle); i++ {
		if runesEqual(haystack[i:i+len(needle)], needle) {
			matches = append(matches, i)
		}
	}
	return matches
}

func indexRunes(haystack, needle []rune) int {
	matches := indexAllRunes(haystack, needle)
	if len(matches) == 0 {
		return -1
	}
	return matches[0]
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
