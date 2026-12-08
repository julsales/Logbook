package judge

import (
	"testing"

	"logbook/internal/ai"
)

func TestPicksTheFirstJudgeOfAnotherFamilyThatFits(t *testing.T) {
	all := []string{"llama3.1:8b", "qwen3:4b", "llama3.2:3b"}
	cases := []struct {
		generator string
		available []string
		hw        ai.Hardware
		want      Pick
	}{
		{"qwen3:14b", all, ai.Hardware{VRAMGB: 16}, Pick{Model: "llama3.1:8b"}},
		{"qwen3:1.7b", all, ai.Hardware{VRAMGB: 4}, Pick{Model: "llama3.2:3b"}},
		{"llama3.2:3b", all, ai.Hardware{VRAMGB: 16}, Pick{Model: "qwen3:4b"}},
		{"gemma3:4b", all, ai.Hardware{RAMGB: 8}, Pick{Model: "qwen3:4b"}},
		// Only a judge that does not fit: nothing is forced on the computer.
		{"qwen3:4b", []string{"llama3.1:8b"}, ai.Hardware{VRAMGB: 4}, Pick{TooLarge: "llama3.1:8b"}},
		// Only a judge of the generator's family: it never judges itself.
		{"llama3.1:8b", []string{"llama3.1:8b"}, ai.Hardware{VRAMGB: 24}, Pick{}},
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
