package judge

import (
	"testing"

	"logbook/internal/ai"
)

func TestPicksTheFirstJudgeOfAnotherFamilyThatFits(t *testing.T) {
	all := []string{"llama3.1:8b", "qwen3:14b"}
	cases := []struct {
		generator string
		available []string
		hw        ai.Hardware
		want      Pick
	}{
		{"qwen3:14b", all, ai.Hardware{VRAMGB: 16}, Pick{Model: "llama3.1:8b"}},
		{"gemma3:4b", all, ai.Hardware{RAMGB: 16}, Pick{Model: "llama3.1:8b"}},
		{"llama3.2:3b", all, ai.Hardware{VRAMGB: 16}, Pick{Model: "qwen3:14b"}},
		// The judge loads alone, so only its own size matters.
		{"qwen3:4b", all, ai.Hardware{VRAMGB: 6}, Pick{Model: "llama3.1:8b"}},
		// Only judges that do not fit: nothing is forced on the computer.
		{"qwen3:4b", all, ai.Hardware{VRAMGB: 4}, Pick{TooLarge: "llama3.1:8b", BelowMinimum: true}},
		{"llama3.2:3b", all, ai.Hardware{VRAMGB: 8}, Pick{TooLarge: "qwen3:14b", BelowMinimum: true}},
		// No judge of another family, on a computer that could not load one.
		{"llama3.2:3b", []string{"llama3.1:8b"}, ai.Hardware{RAMGB: 8}, Pick{BelowMinimum: true}},
		// Only a judge of the generator's family: it never judges itself.
		{"llama3.1:8b", []string{"llama3.1:8b"}, ai.Hardware{VRAMGB: 24}, Pick{}},
		// Judges under 8B gave no reliable signal and never run.
		{"qwen3:8b", []string{"llama3.2:3b", "gemma3:4b", "mistral:7b"}, ai.Hardware{VRAMGB: 24}, Pick{}},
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
