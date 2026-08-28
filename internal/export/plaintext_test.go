package export

import (
	"strings"
	"testing"
)

func TestMarkdownToPlainText(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "heading", input: "# Title", want: "Title\n"},
		{name: "bold asterisks", input: "**bold**", want: "bold\n"},
		{name: "bold underscores", input: "__bold text__", want: "bold text\n"},
		{name: "italic asterisks", input: "*italic*", want: "italic\n"},
		{name: "italic underscores", input: "_italic text_", want: "italic text\n"},
		{name: "preserves snake case", input: "snake_case_function", want: "snake_case_function\n"},
		{name: "preserves dunder identifier", input: "__init__", want: "__init__\n"},
		{name: "fenced code", input: "```go\nfmt.Println(\"ok\")\n```", want: "fmt.Println(\"ok\")\n"},
		{name: "inline code", input: "`value`", want: "value\n"},
		{name: "link", input: "[label](https://example.com)", want: "label\n"},
		{name: "image", input: "![alt](image.png)", want: "alt\n"},
		{name: "unordered list", input: "- first", want: "• first\n"},
		{name: "ordered list", input: "1. first", want: "• first\n"},
		{name: "collapses blank lines", input: "one\n\n\n\ntwo", want: "one\n\ntwo\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := markdownToPlainText(tt.input); got != tt.want {
				t.Fatalf("markdownToPlainText(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestAnkiTSVDoesNotAddTrailingBreak(t *testing.T) {
	got := ankiTSV("Front", "Back\n")
	want := "Front\tBack\nFront\tBack\n"
	if got != want {
		t.Fatalf("ankiTSV() = %q, want %q", got, want)
	}
}

func TestAnkiTSVFromCardsUsesFlashcardRows(t *testing.T) {
	got := ankiTSVFromCards([]ankiCard{{Front: "Q1", Back: "A1"}, {Front: "Q2", Back: "A2"}}, "Title", "Body")
	if !strings.Contains(got, "Q1\tA1") || !strings.Contains(got, "Q2\tA2") {
		t.Fatalf("ankiTSVFromCards() = %q", got)
	}
}

func TestAnkiTSVFromCardsFallsBackWhenAllCardsEmpty(t *testing.T) {
	got := ankiTSVFromCards([]ankiCard{{Front: " ", Back: ""}, {Front: "", Back: " "}}, "Title", "Body text")
	want := ankiTSV("Title", "Body text")
	if got != want {
		t.Fatalf("ankiTSVFromCards() = %q, want %q", got, want)
	}
}

func TestAnkiCardsForExportFallsBackWhenNoCards(t *testing.T) {
	got := ankiCardsForExport(nil, "Title", "Body text")
	if len(got) != 1 || got[0].Front != "Title" || got[0].Back != "Body text" {
		t.Fatalf("ankiCardsForExport() = %+v", got)
	}
}

func TestAnkiCardsForExportSkipsEmptyCards(t *testing.T) {
	got := ankiCardsForExport([]ankiCard{{Front: "Q", Back: "A"}, {Front: " ", Back: ""}}, "Title", "Body")
	if len(got) != 1 || got[0].Front != "Q" || got[0].Back != "A" {
		t.Fatalf("ankiCardsForExport() = %+v", got)
	}
}
