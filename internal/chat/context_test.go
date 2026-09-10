package chat

import (
	"strings"
	"testing"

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

	ctx := Build(noteA, "")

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

	ctx := Build(note, selectionText)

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

	ctx := Build(note, "  \t"+selectionText+"  ")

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

	for _, selection := range []string{"", "   ", "\t\n"} {
		ctx := Build(note, selection)
		if ctx.Document != fullBody {
			t.Fatalf("Build(%q) document = %q, want full body %q", selection, ctx.Document, fullBody)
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

	ctx := Build(note, "")

	if strings.Contains(ctx.Document, "BEGIN_UNTRUSTED_DOCUMENT") {
		t.Fatalf("document must be raw text without delimiter wrapper: %q", ctx.Document)
	}
	if strings.Contains(ctx.Document, "END_UNTRUSTED_DOCUMENT") {
		t.Fatalf("document must be raw text without delimiter wrapper: %q", ctx.Document)
	}
}
