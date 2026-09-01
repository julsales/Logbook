package ai

import (
	"slices"
	"testing"
)

func TestRecommend(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		hw             Hardware
		wantChat       string
		wantAlternate  []string
		wantCompatible []string
	}{
		{
			name:           "cpu only",
			hw:             Hardware{VRAMGB: 0, RAMGB: 16},
			wantChat:       "llama3.2:3b",
			wantAlternate:  nil,
			wantCompatible: []string{"llama3.2:3b"},
		},
		{
			name:           "4gb vram",
			hw:             Hardware{VRAMGB: 4, RAMGB: 16},
			wantChat:       "gemma3:4b",
			wantAlternate:  nil,
			wantCompatible: []string{"gemma3:4b"},
		},
		{
			name:           "between 4 and 6 gb",
			hw:             Hardware{VRAMGB: 5, RAMGB: 16},
			wantChat:       "gemma3:4b",
			wantAlternate:  nil,
			wantCompatible: []string{"gemma3:4b"},
		},
		{
			name:           "6gb vram",
			hw:             Hardware{VRAMGB: 6, RAMGB: 16},
			wantChat:       "gemma3:4b",
			wantAlternate:  []string{"llama3.2:3b"},
			wantCompatible: []string{"gemma3:4b", "llama3.2:3b"},
		},
		{
			name:           "between 6 and 8 gb",
			hw:             Hardware{VRAMGB: 7, RAMGB: 16},
			wantChat:       "gemma3:4b",
			wantAlternate:  []string{"llama3.2:3b"},
			wantCompatible: []string{"gemma3:4b", "llama3.2:3b"},
		},
		{
			name:           "8gb vram",
			hw:             Hardware{VRAMGB: 8, RAMGB: 16},
			wantChat:       "mistral:7b",
			wantAlternate:  []string{"llama3.1:8b"},
			wantCompatible: []string{"gemma3:4b", "llama3.2:3b", "mistral:7b", "llama3.1:8b"},
		},
		{
			name:           "12gb vram",
			hw:             Hardware{VRAMGB: 12, RAMGB: 32},
			wantChat:       "mistral:7b",
			wantAlternate:  []string{"llama3.1:8b"},
			wantCompatible: []string{"gemma3:4b", "llama3.2:3b", "mistral:7b", "llama3.1:8b"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := Recommend(tt.hw)

			if rec.ChatModel != tt.wantChat {
				t.Fatalf("ChatModel = %q, want %q", rec.ChatModel, tt.wantChat)
			}
			if rec.EmbedModel != EmbedModel {
				t.Fatalf("EmbedModel = %q, want %q", rec.EmbedModel, EmbedModel)
			}
			if !slices.Equal(rec.AlternateChat, tt.wantAlternate) {
				t.Fatalf("AlternateChat = %v, want %v", rec.AlternateChat, tt.wantAlternate)
			}
			if !slices.Equal(rec.Compatible, tt.wantCompatible) {
				t.Fatalf("Compatible = %v, want %v", rec.Compatible, tt.wantCompatible)
			}
		})
	}
}

func TestRecommend_compatibleNeverIncludesLargeModelsBelow8GB(t *testing.T) {
	t.Parallel()

	large := []string{"mistral:7b", "llama3.1:8b"}
	thresholds := []float64{0, 4, 5, 6, 7, 7.9}

	for _, vram := range thresholds {
		rec := Recommend(Hardware{VRAMGB: vram, RAMGB: 16})
		for _, id := range large {
			if slices.Contains(rec.Compatible, id) {
				t.Fatalf("VRAM %.1fGB: Compatible must not include %q, got %v", vram, id, rec.Compatible)
			}
		}
	}
}

func TestRecommend_embedAlwaysNomic(t *testing.T) {
	t.Parallel()

	cases := []Hardware{
		{VRAMGB: 0, RAMGB: 8},
		{VRAMGB: 4, RAMGB: 16},
		{VRAMGB: 8, RAMGB: 32},
	}
	for _, hw := range cases {
		if got := Recommend(hw).EmbedModel; got != "nomic-embed-text" {
			t.Fatalf("Recommend(%+v).EmbedModel = %q, want nomic-embed-text", hw, got)
		}
	}
}

func TestRecommend_excludesModelsExceedingRAM(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		hw             Hardware
		wantChat       string
		wantAlternate  []string
		wantCompatible []string
		forbid         []string
	}{
		{
			name:           "8gb vram but 8gb ram cannot fit 7b",
			hw:             Hardware{VRAMGB: 8, RAMGB: 8},
			wantChat:       "gemma3:4b",
			wantAlternate:  []string{"llama3.2:3b"},
			wantCompatible: []string{"gemma3:4b", "llama3.2:3b"},
			forbid:         []string{"mistral:7b", "llama3.1:8b"},
		},
		{
			name:           "8gb vram but 4gb ram falls back to 3b",
			hw:             Hardware{VRAMGB: 8, RAMGB: 4},
			wantChat:       "llama3.2:3b",
			wantAlternate:  nil,
			wantCompatible: []string{"llama3.2:3b"},
			forbid:         []string{"gemma3:4b", "mistral:7b", "llama3.1:8b"},
		},
		{
			name:           "4gb vram but 4gb ram cannot fit 4b",
			hw:             Hardware{VRAMGB: 4, RAMGB: 4},
			wantChat:       "llama3.2:3b",
			wantAlternate:  nil,
			wantCompatible: []string{"llama3.2:3b"},
			forbid:         []string{"gemma3:4b", "mistral:7b", "llama3.1:8b"},
		},
		{
			name:           "cpu with 4gb ram keeps 3b only",
			hw:             Hardware{VRAMGB: 0, RAMGB: 4},
			wantChat:       "llama3.2:3b",
			wantAlternate:  nil,
			wantCompatible: []string{"llama3.2:3b"},
			forbid:         []string{"gemma3:4b", "mistral:7b", "llama3.1:8b"},
		},
		{
			name:           "below 4gb ram recommends no chat model",
			hw:             Hardware{VRAMGB: 0, RAMGB: 3.9},
			wantChat:       "",
			wantAlternate:  nil,
			wantCompatible: nil,
			forbid:         []string{"llama3.2:3b", "gemma3:4b", "mistral:7b", "llama3.1:8b"},
		},
		{
			name:           "8gb vram with 2gb ram recommends no chat model",
			hw:             Hardware{VRAMGB: 8, RAMGB: 2},
			wantChat:       "",
			wantAlternate:  nil,
			wantCompatible: nil,
			forbid:         []string{"llama3.2:3b", "gemma3:4b", "mistral:7b", "llama3.1:8b"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := Recommend(tt.hw)
			if rec.ChatModel != tt.wantChat {
				t.Fatalf("ChatModel = %q, want %q", rec.ChatModel, tt.wantChat)
			}
			if !slices.Equal(rec.AlternateChat, tt.wantAlternate) {
				t.Fatalf("AlternateChat = %v, want %v", rec.AlternateChat, tt.wantAlternate)
			}
			if !slices.Equal(rec.Compatible, tt.wantCompatible) {
				t.Fatalf("Compatible = %v, want %v", rec.Compatible, tt.wantCompatible)
			}
			for _, id := range tt.forbid {
				if rec.ChatModel == id {
					t.Fatalf("ChatModel must not be %q when RAM is %.0fGB", id, tt.hw.RAMGB)
				}
				if slices.Contains(rec.AlternateChat, id) {
					t.Fatalf("AlternateChat must not include %q, got %v", id, rec.AlternateChat)
				}
				if slices.Contains(rec.Compatible, id) {
					t.Fatalf("Compatible must not include %q, got %v", id, rec.Compatible)
				}
			}
		})
	}
}
