package quizzes

import (
	"errors"
	"strings"
	"testing"
)

func mc(prompt string, correct int, texts ...string) ItemInput {
	alternatives := make([]Alternative, len(texts))
	for i, text := range texts {
		alternatives[i] = Alternative{Text: text, Correct: i == correct}
	}
	return ItemInput{Type: ItemMultipleChoice, Prompt: prompt, Alternatives: alternatives}
}

func TestNormalizeItem(t *testing.T) {
	tests := []struct {
		name    string
		input   ItemInput
		wantErr error
		check   func(t *testing.T, got ItemInput)
	}{
		{
			name:  "typed answer is trimmed and has no alternatives",
			input: ItemInput{Type: ItemTyped, Prompt: "  Where is ATP made? ", Answer: " Mitochondria ", Alternatives: []Alternative{{Text: "x"}}},
			check: func(t *testing.T, got ItemInput) {
				if got.Prompt != "Where is ATP made?" || got.Answer != "Mitochondria" || len(got.Alternatives) != 0 {
					t.Fatalf("got %+v", got)
				}
			},
		},
		{
			name:  "multiple choice answer is the correct alternative",
			input: mc("Where is ATP made?", 1, " Nucleus ", "Mitochondria", "Ribosome"),
			check: func(t *testing.T, got ItemInput) {
				if got.Answer != "Mitochondria" || got.Alternatives[0].Text != "Nucleus" {
					t.Fatalf("got %+v", got)
				}
			},
		},
		{name: "unknown type", input: ItemInput{Type: "essay", Prompt: "p", Answer: "a"}, wantErr: ErrUnknownItemType},
		{name: "empty prompt", input: ItemInput{Type: ItemTyped, Prompt: "  ", Answer: "a"}, wantErr: ErrEmptyPrompt},
		{name: "typed without answer", input: ItemInput{Type: ItemTyped, Prompt: "p"}, wantErr: ErrEmptyAnswer},
		{name: "one alternative", input: mc("p", 0, "a"), wantErr: ErrAlternativeCount},
		{name: "six alternatives", input: mc("p", 0, "a", "b", "c", "d", "e", "f"), wantErr: ErrAlternativeCount},
		{name: "empty alternative", input: mc("p", 0, "a", " "), wantErr: ErrEmptyAlternative},
		{name: "duplicate alternative", input: mc("p", 0, "Paris", " paris "), wantErr: ErrDuplicateAlternative},
		{name: "no correct alternative", input: mc("p", -1, "a", "b"), wantErr: ErrCorrectCount},
		{
			name:    "two correct alternatives",
			input:   ItemInput{Type: ItemMultipleChoice, Prompt: "p", Alternatives: []Alternative{{Text: "a", Correct: true}, {Text: "b", Correct: true}}},
			wantErr: ErrCorrectCount,
		},
		{name: "prompt too long", input: ItemInput{Type: ItemTyped, Prompt: strings.Repeat("x", MaxPromptRunes+1), Answer: "a"}, wantErr: ErrItemTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeItem(tt.input)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("NormalizeItem() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeItem() error = %v", err)
			}
			tt.check(t, got)
		})
	}
}

func TestValidateGeneratedRejectsAnswersInThePrompt(t *testing.T) {
	tests := []struct {
		name  string
		input ItemInput
		leaks bool
	}{
		{name: "typed answer in prompt", input: ItemInput{Type: ItemTyped, Prompt: "Mitochondria make ATP. What makes ATP?", Answer: "mitochondria"}, leaks: true},
		{name: "typed answer absent", input: ItemInput{Type: ItemTyped, Prompt: "What makes ATP?", Answer: "Mitochondria"}},
		{name: "correct alternative in prompt", input: mc("The mitochondria makes ATP. Which organelle makes ATP?", 0, "The mitochondria", "The nucleus"), leaks: true},
		{name: "correct alternative absent", input: mc("Which organelle makes ATP?", 0, "Mitochondria", "Nucleus")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateGenerated(tt.input)
			if tt.leaks != errors.Is(err, ErrAnswerInPrompt) {
				t.Fatalf("ValidateGenerated() error = %v, leaks = %v", err, tt.leaks)
			}
			if !tt.leaks && err != nil {
				t.Fatalf("ValidateGenerated() error = %v", err)
			}
		})
	}
}
