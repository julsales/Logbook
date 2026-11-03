package studytools

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestValidateCandidate_normalizesAndAcceptsFlashcards(t *testing.T) {
	candidate := Candidate{
		Kind: KindFlashcards,
		Items: []Item{
			{Front: "  What is ATP? ", Back: " Energy currency "},
			{Front: "Where is ATP made?", Back: "Mitochondria"},
			{Front: "What powers ATP synthase?", Back: "A proton gradient"},
		},
	}

	got, err := NormalizeCandidate(candidate)
	if err != nil {
		t.Fatalf("NormalizeCandidate() error = %v", err)
	}
	if got.Items[0].Front != "What is ATP?" || got.Items[0].Back != "Energy currency" {
		t.Fatalf("normalized item = %+v", got.Items[0])
	}
}

func TestValidateCandidate_rejectsInvalidKindCountAndDuplicateOnly(t *testing.T) {
	base := []Item{{Front: "a", Back: "b"}, {Front: "c", Back: "d"}, {Front: "e", Back: "f"}}
	tests := []struct {
		name      string
		candidate Candidate
		want      error
	}{
		{"unknown kind", Candidate{Kind: Kind("flashcardz"), Items: base}, ErrUnknownKind},
		{"too few", Candidate{Kind: KindFlashcards, Items: base[:2]}, ErrInvalidItemCount},
		{"too many", Candidate{Kind: KindFlashcards, Items: append(append(append(append([]Item{}, base...), base...), base...), base[:2]...)}, ErrInvalidItemCount},
		{"duplicate only", Candidate{Kind: KindFlashcards, Items: []Item{{Front: "same", Back: "same"}, {Front: "same", Back: "same"}, {Front: "same", Back: "same"}}}, ErrDuplicateOnly},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NormalizeCandidate(test.candidate); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestNormalizeCandidate_rejectsCrossContaminatedFields(t *testing.T) {
	quizWithCardFields := Candidate{Kind: KindQuiz, Items: []Item{
		{Prompt: "p1", Answer: "a1", Front: "front"},
		{Prompt: "p2", Answer: "a2"},
		{Prompt: "p3", Answer: "a3"},
	}}
	if _, err := NormalizeCandidate(quizWithCardFields); !errors.Is(err, ErrEmptyItem) {
		t.Fatalf("quiz with front/back error = %v, want %v", err, ErrEmptyItem)
	}
	cardsWithQuizFields := Candidate{Kind: KindFlashcards, Items: []Item{
		{Front: "f1", Back: "b1", Prompt: "prompt"},
		{Front: "f2", Back: "b2"},
		{Front: "f3", Back: "b3"},
	}}
	if _, err := NormalizeCandidate(cardsWithQuizFields); !errors.Is(err, ErrEmptyItem) {
		t.Fatalf("flashcards with prompt/answer error = %v, want %v", err, ErrEmptyItem)
	}
}

func TestDecodeCandidate_rejectsUnknownFieldsAndOversizedPayload(t *testing.T) {
	unknown := `{"kind":"flashcards","items":[{"front":"a","back":"b"},{"front":"c","back":"d"},{"front":"e","back":"f"}],"path":"/tmp"}`
	if _, err := DecodeCandidate([]byte(unknown)); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("unknown field error = %v, want %v", err, ErrInvalidPayload)
	}
	if _, err := DecodeCandidate([]byte(strings.Repeat("x", MaxPayloadBytes+1))); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("oversized payload error = %v, want %v", err, ErrPayloadTooLarge)
	}
}

func TestValidateInput_rejectsOversizedInput(t *testing.T) {
	if err := ValidateInput(strings.Repeat("x", MaxInputBytes+1)); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("ValidateInput() error = %v, want %v", err, ErrInputTooLarge)
	}
}

func TestNormalizeCandidate_keepsItemsThatWouldCollideOnANulSeparator(t *testing.T) {
	candidate := Candidate{Kind: KindFlashcards, Items: []Item{
		{Front: "a\x00b", Back: "c"},
		{Front: "a", Back: "b\x00c"},
		{Front: "q", Back: "a"},
	}}
	got, err := NormalizeCandidate(candidate)
	if err != nil {
		t.Fatalf("NormalizeCandidate() error = %v", err)
	}
	if len(got.Items) != 3 {
		t.Fatalf("items = %+v, want 3 distinct pairs", got.Items)
	}
}

func TestNormalizeCandidate_rejectsOversizedItem(t *testing.T) {
	itemText := strings.Repeat("x", MaxItemBytes+1)
	candidate := Candidate{Kind: KindFlashcards, Items: []Item{
		{Front: itemText, Back: "a"},
		{Front: "b", Back: "b"},
		{Front: "c", Back: "c"},
	}}
	if _, err := NormalizeCandidate(candidate); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("NormalizeCandidate() error = %v, want %v", err, ErrPayloadTooLarge)
	}
}

func TestNormalizeCandidate_rejectsOversizedAggregatePayload(t *testing.T) {
	items := make([]Item, MaxItems)
	for i := range items {
		items[i] = Item{
			Front: strings.Repeat(string(rune('a'+i)), MaxItemBytes/2),
			Back:  strings.Repeat(string(rune('A'+i)), MaxItemBytes/2),
		}
	}
	candidate := Candidate{Kind: KindFlashcards, Items: items}
	payload, err := json.Marshal(candidate)
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) <= MaxPayloadBytes {
		t.Fatalf("test payload = %d bytes, want more than %d", len(payload), MaxPayloadBytes)
	}
	for _, item := range candidate.Items {
		if len([]byte(item.Front)) >= MaxItemBytes || len([]byte(item.Back)) >= MaxItemBytes {
			t.Fatal("test item unexpectedly exceeds its individual limit")
		}
	}
	if _, err := NormalizeCandidate(candidate); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("NormalizeCandidate() error = %v, want %v", err, ErrPayloadTooLarge)
	}
}
