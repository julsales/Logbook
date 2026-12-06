package quizgen

import (
	"errors"
	"strings"
	"testing"

	"logbook/internal/quizzes"
)

func TestDecodeItemsKeepsValidItemsAndRejectsTheRest(t *testing.T) {
	tests := []struct {
		name     string
		itemType quizzes.ItemType
		payload  string
		kept     int
		rejected []string
		wantErr  error
	}{
		{
			name:     "valid multiple choice",
			itemType: quizzes.ItemMultipleChoice,
			payload:  `{"questions":[{"bloom":"recall","prompt":"Which organelle makes ATP?","alternatives":[{"text":"Nucleus","correct":false},{"text":"Mitochondria","correct":true},{"text":"Ribosome","correct":false}],"explanation":"The note says so."}]}`,
			kept:     1,
		},
		{
			name:     "valid typed in a bare array",
			itemType: quizzes.ItemTyped,
			payload:  `[{"prompt":"What molecule stores energy?","answer":"ATP"}]`,
			kept:     1,
		},
		{
			name:     "items key accepted",
			itemType: quizzes.ItemTyped,
			payload:  `{"items":[{"prompt":"What molecule stores energy?","answer":"ATP"}]}`,
			kept:     1,
		},
		{
			name:     "one bad item among good ones",
			itemType: quizzes.ItemTyped,
			payload:  `{"questions":[{"prompt":"What molecule stores energy?","answer":"ATP"},{"prompt":42,"answer":"x"},{"prompt":"Where is DNA kept?","answer":"Nucleus"}]}`,
			kept:     2,
			rejected: []string{"prompt"},
		},
		{
			name:     "missing fields",
			itemType: quizzes.ItemTyped,
			payload:  `{"questions":[{"prompt":"No answer here?"},{"answer":"orphan"},{"prompt":"Where is DNA kept?","answer":"Nucleus"}]}`,
			kept:     1,
			rejected: []string{"answer", "prompt"},
		},
		{
			name:     "item that is not an object",
			itemType: quizzes.ItemTyped,
			payload:  `{"questions":["just text",{"prompt":"Where is DNA kept?","answer":"Nucleus"}]}`,
			kept:     1,
			rejected: []string{"object"},
		},
		{
			name:     "duplicate and empty alternatives",
			itemType: quizzes.ItemMultipleChoice,
			payload: `{"questions":[
				{"prompt":"A?","alternatives":[{"text":"Same","correct":true},{"text":"same ","correct":false}]},
				{"prompt":"B?","alternatives":[{"text":"","correct":true},{"text":"Other","correct":false}]},
				{"prompt":"Which organelle makes ATP?","alternatives":[{"text":"Nucleus","correct":false},{"text":"Mitochondria","correct":true}]}]}`,
			kept:     1,
			rejected: []string{"repeats", "empty"},
		},
		{
			name:     "not exactly one correct",
			itemType: quizzes.ItemMultipleChoice,
			payload: `{"questions":[
				{"prompt":"A?","alternatives":[{"text":"One","correct":true},{"text":"Two","correct":true}]},
				{"prompt":"B?","alternatives":[{"text":"One","correct":false},{"text":"Two","correct":false}]},
				{"prompt":"Which organelle makes ATP?","alternatives":[{"text":"Nucleus","correct":false},{"text":"Mitochondria","correct":true}]}]}`,
			kept:     1,
			rejected: []string{"exactly one", "exactly one"},
		},
		{
			name:     "wrong alternative types",
			itemType: quizzes.ItemMultipleChoice,
			payload: `{"questions":[
				{"prompt":"A?","alternatives":["One","Two"]},
				{"prompt":"B?","alternatives":[{"text":"One","correct":"yes"},{"text":"Two","correct":false}]},
				{"prompt":"Which organelle makes ATP?","alternatives":[{"text":"Nucleus","correct":false},{"text":"Mitochondria","correct":true}]}]}`,
			kept:     1,
			rejected: []string{"alternatives", "alternatives"},
		},
		{
			name:     "answer leaks into the prompt",
			itemType: quizzes.ItemTyped,
			payload:  `{"questions":[{"prompt":"ATP is the energy currency. What is the energy currency?","answer":"ATP"},{"prompt":"Where is DNA kept?","answer":"Nucleus"}]}`,
			kept:     1,
			rejected: []string{"answer appears"},
		},
		{
			name:     "duplicate prompts",
			itemType: quizzes.ItemTyped,
			payload:  `{"questions":[{"prompt":"Where is DNA kept?","answer":"Nucleus"},{"prompt":"where is  DNA kept?","answer":"Nucleus"}]}`,
			kept:     1,
			rejected: []string{"repeats"},
		},
		{
			name:     "nothing valid",
			itemType: quizzes.ItemTyped,
			payload:  `{"questions":[{"prompt":"","answer":""}]}`,
			wantErr:  ErrNoValidItems,
		},
		{
			name:     "no question list",
			itemType: quizzes.ItemTyped,
			payload:  `{"quiz":"none"}`,
			wantErr:  ErrNoValidItems,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DecodeItems(tt.itemType, []byte(tt.payload))
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("DecodeItems() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodeItems() error = %v", err)
			}
			if len(got.Items) != tt.kept {
				t.Fatalf("kept %d items %+v, want %d (rejected %+v)", len(got.Items), got.Items, tt.kept, got.Rejected)
			}
			if len(got.Rejected) != len(tt.rejected) {
				t.Fatalf("rejected = %+v, want %d", got.Rejected, len(tt.rejected))
			}
			for i, reason := range tt.rejected {
				if !strings.Contains(got.Rejected[i].Reason, reason) {
					t.Fatalf("rejection %d = %q, want it to mention %q", i, got.Rejected[i].Reason, reason)
				}
			}
			for _, item := range got.Items {
				if item.Type != tt.itemType {
					t.Fatalf("item type = %q, want %q", item.Type, tt.itemType)
				}
			}
		})
	}
}

func TestDecodeItemsKeepsAtMostTheLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"questions":[`)
	for i := 0; i < MaxItemsPerType+3; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"prompt":"Question number ` + string(rune('a'+i)) + `?","answer":"Answer"}`)
	}
	b.WriteString(`]}`)
	got, err := DecodeItems(quizzes.ItemTyped, []byte(b.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != MaxItemsPerType {
		t.Fatalf("kept %d, want %d", len(got.Items), MaxItemsPerType)
	}
}
