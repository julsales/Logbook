package quizzes

import (
	"reflect"
	"strings"
	"testing"
)

func TestClozeLineUsesVisibleMarkdownText(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{
			name: "link text instead of URL",
			line: "Plants use [photosynthesis](https://example.com)",
			want: "photosynthesis",
		},
		{
			name: "intra-word underscores",
			line: "We use snake_case",
			want: "snake_case",
		},
		{name: "escaped underscores", line: `We use snake\_case`, want: "snake_case"},
		{name: "inline code underscores", line: "We use `snake_case`", want: "snake_case"},
		{name: "emphasis", line: "We use _photosynthesis_", want: "photosynthesis"},
		{name: "bold link label", line: "Plants use [**photosynthesis**](https://example.com)", want: "photosynthesis"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			question, ok := clozeLine(tt.line)
			if !ok {
				t.Fatalf("clozeLine(%q) rejected visible text", tt.line)
			}
			if question.Answer != tt.want {
				t.Fatalf("clozeLine(%q).Answer = %q, want %q", tt.line, question.Answer, tt.want)
			}
			if !answersMatch(question.Answer, tt.want) {
				t.Fatalf("answersMatch(%q, %q) = false, want true", question.Answer, tt.want)
			}
		})
	}
}

func TestPracticeLinesSkipsFencesWithMatchingCharAndLength(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "tilde fence",
			body: "~~~text\nsecret tilde phrase\n~~~\nVisible words here\n",
		},
		{
			name: "different fence character",
			body: "~~~text\n```\nsecret character phrase\n```\n~~~\nVisible words here\n",
		},
		{
			name: "shorter closing fence",
			body: "````text\n```\nsecret length phrase\n```\n````\nVisible words here\n",
		},
		{name: "longer closing fence", body: "~~~text\nsecret hidden phrase\n~~~~\nVisible words here\n"},
		{name: "trailing text is not a close", body: "```text\n```not a close\nsecret hidden phrase\n```\nVisible words here\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := practiceLines(tt.body)
			if !reflect.DeepEqual(got, []string{"Visible words here"}) {
				t.Fatalf("practiceLines() = %#v, want only visible prose", got)
			}
		})
	}
}

func TestClozeLineBoundsWorkForRepeatedWords(t *testing.T) {
	line := strings.Repeat("energy ", 4096)
	var ok bool
	allocs := testing.AllocsPerRun(1, func() {
		_, ok = clozeLine(line)
	})
	if ok {
		t.Fatal("clozeLine() generated a question for a line with only repeated words")
	}
	if allocs > 256 {
		t.Fatalf("clozeLine() made %.0f allocations for a repeated-word line; want bounded work at most 256", allocs)
	}
}

func TestClozeLineKeepsInsertedBlankNearEnd(t *testing.T) {
	line := "begin ____ " + strings.Repeat("量子計算 ", 30) + "πλαίσιο distinctive τέρμα"
	question, ok := clozeLine(line)
	if !ok {
		t.Fatal("clozeLine() rejected a long line with an answer near the end")
	}
	if question.Answer != "τέρμα" {
		t.Fatalf("clozeLine().Answer = %q, want %q", question.Answer, "τέρμα")
	}
	if !strings.HasSuffix(question.Prompt, "πλαίσιο distinctive ____") {
		t.Fatalf("clozeLine().Prompt = %q, want context around the inserted blank", question.Prompt)
	}
}

func BenchmarkClozeLineRepeatedWords(b *testing.B) {
	for _, size := range []struct {
		name  string
		words int
	}{{"1000", 1000}, {"4000", 4000}} {
		b.Run(size.name, func(b *testing.B) {
			line := strings.Repeat("energy ", size.words)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				clozeLine(line)
			}
		})
	}
}
