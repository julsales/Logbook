package chat

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"logbook/internal/notes"
)

const (
	otherNoteToken = "OTHER_NOTE_UNIQUE_TOKEN_xyz"
	prefixToken    = "PREFIX_TOKEN_OUTSIDE_WINDOW"
	suffixToken    = "SUFFIX_TOKEN_OUTSIDE_WINDOW"
	selectionText  = "MIDDLE_SELECTION_phrase"
)

func TestBuild_excludesPlantedTokenFromDifferentNote(t *testing.T) {
	noteA := notes.Note{
		ID:           1,
		Title:        "Note A",
		BodyMarkdown: "Content from note A only.",
	}
	_ = notes.Note{
		ID:           2,
		Title:        "Note B",
		BodyMarkdown: otherNoteToken + " secret content",
	}

	ctx, err := Build(noteA, Selection{})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if strings.Contains(ctx.Document, otherNoteToken) {
		t.Fatalf("document must not contain token from another note: %q", ctx.Document)
	}
	if ctx.NoteID != noteA.ID {
		t.Fatalf("NoteID = %d, want %d", ctx.NoteID, noteA.ID)
	}
}

func TestBuild_nonEmptySelection_usesSelectionWithSurroundWindow(t *testing.T) {
	filler := strings.Repeat("f", SurroundWindowRunes+100)
	body := prefixToken + filler + selectionText + filler + suffixToken
	note := notes.Note{
		ID:           42,
		BodyMarkdown: body,
	}

	ctx, err := Build(note, Selection{Text: selectionText})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if !strings.Contains(ctx.Document, selectionText) {
		t.Fatalf("document must contain selection %q, got %q", selectionText, ctx.Document)
	}
	if strings.Contains(ctx.Document, prefixToken) {
		t.Fatalf("document must not contain prefix token outside surround window: %q", ctx.Document)
	}
	if strings.Contains(ctx.Document, suffixToken) {
		t.Fatalf("document must not contain suffix token outside surround window: %q", ctx.Document)
	}
	if ctx.NoteID != note.ID {
		t.Fatalf("NoteID = %d, want %d", ctx.NoteID, note.ID)
	}
}

func TestBuild_nonEmptySelection_trimsWhitespace(t *testing.T) {
	body := "Intro paragraph.\n\n" + selectionText + "\n\nOutro paragraph."
	note := notes.Note{
		ID:           7,
		BodyMarkdown: body,
	}

	ctx, err := Build(note, Selection{Text: "  \t" + selectionText + "  "})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if !strings.Contains(ctx.Document, selectionText) {
		t.Fatalf("document must contain trimmed selection %q, got %q", selectionText, ctx.Document)
	}
}

func TestBuild_emptySelection_usesFullNoteBody(t *testing.T) {
	const fullBody = "First paragraph.\n\nSecond paragraph with detail."
	note := notes.Note{
		ID:           99,
		BodyMarkdown: fullBody,
	}

	for _, selection := range []Selection{{}, {Text: "   "}, {Text: "\t\n"}} {
		ctx, err := Build(note, selection)
		if err != nil {
			t.Fatalf("Build(%q) error = %v", selection.Text, err)
		}
		if ctx.Document != fullBody {
			t.Fatalf("Build(%q) document = %q, want full body %q", selection.Text, ctx.Document, fullBody)
		}
		if ctx.NoteID != note.ID {
			t.Fatalf("NoteID = %d, want %d", ctx.NoteID, note.ID)
		}
	}
}

func TestBuild_documentIsRawWithoutDelimiters(t *testing.T) {
	note := notes.Note{
		ID:           3,
		BodyMarkdown: "Raw note body text.",
	}

	ctx, err := Build(note, Selection{})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if strings.Contains(ctx.Document, "BEGIN_UNTRUSTED_DOCUMENT") {
		t.Fatalf("document must be raw text without delimiter wrapper: %q", ctx.Document)
	}
	if strings.Contains(ctx.Document, "END_UNTRUSTED_DOCUMENT") {
		t.Fatalf("document must be raw text without delimiter wrapper: %q", ctx.Document)
	}
}

func TestBuild_duplicateSelection_usesProvidedOffsets(t *testing.T) {
	const dup = "REPEAT_ME"
	// First occurrence is near the start; the real selection is the second one, with distinct surround markers.
	body := "AAA " + dup + " EARLY_MARKER " + strings.Repeat("x", SurroundWindowRunes+20) + " LATE_MARKER " + dup + " BBB"
	note := notes.Note{ID: 11, BodyMarkdown: body}

	// Locate the second occurrence in runes and pass those offsets.
	bodyRunes := []rune(body)
	first := indexRunes(bodyRunes, []rune(dup))
	if first < 0 {
		t.Fatal("fixture missing first duplicate")
	}
	second := indexRunes(bodyRunes[first+len([]rune(dup)):], []rune(dup))
	if second < 0 {
		t.Fatal("fixture missing second duplicate")
	}
	start := first + len([]rune(dup)) + second
	end := start + utf8.RuneCountInString(dup)

	ctx, err := Build(note, Selection{Text: dup, HasOffsets: true, Start: start, End: end})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if !strings.Contains(ctx.Document, "LATE_MARKER") {
		t.Fatalf("document must surround the second occurrence, got %q", ctx.Document)
	}
	if strings.Contains(ctx.Document, "EARLY_MARKER") {
		t.Fatalf("document must not surround the first duplicate, got %q", ctx.Document)
	}
}

func TestBuild_duplicateSelection_withoutOffsets_isAmbiguous(t *testing.T) {
	const dup = "REPEAT_ME"
	note := notes.Note{
		ID:           12,
		BodyMarkdown: "one " + dup + " two " + dup + " three",
	}

	_, err := Build(note, Selection{Text: dup})
	if !errors.Is(err, ErrAmbiguousSelection) {
		t.Fatalf("Build() error = %v, want ErrAmbiguousSelection", err)
	}
}

func TestBuild_selectionNotInNote_isRejected(t *testing.T) {
	note := notes.Note{
		ID:           13,
		BodyMarkdown: "Only content that belongs to this note.",
	}

	_, err := Build(note, Selection{Text: "STALE_OR_CROSS_NOTE_SELECTION"})
	if !errors.Is(err, ErrSelectionNotInNote) {
		t.Fatalf("Build() error = %v, want ErrSelectionNotInNote", err)
	}
}

func TestBuild_invalidOffsets_areRejected(t *testing.T) {
	note := notes.Note{
		ID:           14,
		BodyMarkdown: "short body",
	}

	_, err := Build(note, Selection{Text: "short", HasOffsets: true, Start: 0, End: 100})
	if !errors.Is(err, ErrInvalidSelectionRange) {
		t.Fatalf("Build() error = %v, want ErrInvalidSelectionRange", err)
	}
}
