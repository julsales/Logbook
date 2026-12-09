package judge

import (
	"testing"

	"logbook/internal/ai"
)

func TestPicksTheFirstJudgeOfAnotherFamilyThatFits(t *testing.T) {
	all := []string{"llama3.1:8b", "qwen3:14b"}
	big := ai.Hardware{VRAMGB: 16, RAMGB: 31}
	// A 16 GB computer reports less: the system and the video chip keep some.
	sixteen := ai.Hardware{RAMGB: 13.8}
	smallCard := ai.Hardware{VRAMGB: 4, RAMGB: 15.4}
	cases := []struct {
		generator string
		available []string
		hw        ai.Hardware
		want      Pick
	}{
		{"qwen3:14b", all, big, Pick{Model: "llama3.1:8b"}},
		{"llama3.2:3b", all, big, Pick{Model: "qwen3:14b"}},
		// 16 GB of RAM is enough, with a small video card or none.
		{"gemma3:4b", all, sixteen, Pick{Model: "llama3.1:8b"}},
		{"qwen3:4b", all, smallCard, Pick{Model: "llama3.1:8b"}},
		// Under 16 GB of RAM is below the minimum, whatever the video card.
		{"qwen3:4b", all, ai.Hardware{VRAMGB: 8, RAMGB: 11.7}, Pick{BelowMinimum: true}},
		{"llama3.2:3b", []string{"llama3.1:8b"}, ai.Hardware{RAMGB: 7.6}, Pick{BelowMinimum: true}},
		// A larger judge than the computer holds is not forced on it.
		{"llama3.2:3b", all, smallCard, Pick{TooLarge: "qwen3:14b", BelowMinimum: true}},
		// Only a judge of the generator's family: it never judges itself.
		{"llama3.1:8b", []string{"llama3.1:8b"}, big, Pick{}},
		// Judges under 8B gave no reliable signal and never run.
		{"qwen3:8b", []string{"llama3.2:3b", "gemma3:4b", "mistral:7b"}, big, Pick{}},
	}
	for _, c := range cases {
		if got := For(c.generator, c.available, c.hw); got != c.want {
			t.Errorf("For(%s, %v, %+v) = %+v, want %+v", c.generator, c.available, c.hw, got, c.want)
		}
	}
	if Family("hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M") != "qwen" {
		t.Error("the Socratic model is a Qwen fine-tune")
	}
}

// A model whose only classifier was fitted on qwen3:14b.
func TestAQwenOnlyClassifierChecksOtherFamiliesOnBigEnoughComputers(t *testing.T) {
	qwen := []string{"qwen3:14b"}
	cases := []struct {
		generator string
		hw        ai.Hardware
		want      Pick
	}{
		{"gemma3:4b", ai.Hardware{VRAMGB: 16, RAMGB: 31}, Pick{Model: "qwen3:14b"}},
		{"llama3.2:3b", ai.Hardware{RAMGB: 31}, Pick{Model: "qwen3:14b"}},
		{"gemma3:4b", ai.Hardware{VRAMGB: 8, RAMGB: 15.4}, Pick{TooLarge: "qwen3:14b", BelowMinimum: true}},
		// Reasoning needs a longer window: a 12 GB card is not enough alone.
		{"gemma3:4b", ai.Hardware{VRAMGB: 12, RAMGB: 15.4}, Pick{TooLarge: "qwen3:14b", BelowMinimum: true}},
		// Qwen generators never judge themselves, whatever the computer.
		{"qwen3:14b", ai.Hardware{VRAMGB: 24, RAMGB: 63}, Pick{}},
		{"qwen3:4b", ai.Hardware{RAMGB: 15.4}, Pick{}},
	}
	for _, c := range cases {
		if got := For(c.generator, qwen, c.hw); got != c.want {
			t.Errorf("For(%s, %+v) = %+v, want %+v", c.generator, c.hw, got, c.want)
		}
	}
}

func TestGemma4E4BChecksQwenOnModest16GBHardware(t *testing.T) {
	both := []string{"qwen3:14b", "gemma4:e4b"}
	cases := []struct {
		generator string
		hw        ai.Hardware
		want      Pick
	}{
		// Qwen generators pair with gemma4:e4b even on 8 GB VRAM or 16 GB RAM CPU-only.
		{"qwen3:14b", ai.Hardware{VRAMGB: 16, RAMGB: 31}, Pick{Model: "gemma4:e4b"}},
		{"qwen3:8b", ai.Hardware{VRAMGB: 8, RAMGB: 15.4}, Pick{Model: "gemma4:e4b"}},
		{"qwen3:4b", ai.Hardware{RAMGB: 13.8}, Pick{Model: "gemma4:e4b"}},
		// Llama on 8 GB VRAM falls back from qwen3:14b (too large) to gemma4:e4b.
		{"llama3.2:3b", ai.Hardware{VRAMGB: 8, RAMGB: 15.4}, Pick{Model: "gemma4:e4b"}},
		// Gemma never judges itself.
		{"gemma3:4b", ai.Hardware{VRAMGB: 16, RAMGB: 31}, Pick{}},
	}
	for i, c := range cases {
		avail := both
		if i == 4 {
			avail = []string{"gemma4:e4b"}
		}
		if got := For(c.generator, avail, c.hw); got != c.want {
			t.Errorf("case %d: For(%s, %v, %+v) = %+v, want %+v", i, c.generator, avail, c.hw, got, c.want)
		}
	}
	if !canReason("gemma4:e4b") {
		t.Error("gemma4:e4b must be recognized as a reasoning judge")
	}
}
