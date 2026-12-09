package judge

import (
	"testing"

	"logbook/internal/ml/validity"
)

func TestCheckRefusesAnotherPromptOrAJudgeTheAppCannotDownload(t *testing.T) {
	if PromptVersion() != "80bc54e98576" {
		t.Fatalf("PromptVersion() = %s, the embedded instructions differ from Logbook-ML's", PromptVersion())
	}
	spec := validity.JudgeSpec{Name: "llama-3.1-8b", Ollama: "llama3.1:8b", Prompt: "80bc54e98576"}
	if err := Check(spec); err != nil {
		t.Fatalf("Check() = %v", err)
	}
	other := spec
	other.Prompt = "000000000000"
	if err := Check(other); err == nil {
		t.Fatal("another prompt version accepted")
	}
	other = spec
	other.Ollama = "ministral-3:8b"
	if err := Check(other); err == nil {
		t.Fatal("a judge outside the catalog accepted")
	}
}

func TestCheckNeedsTheReasoningSettingOfAReasoningJudge(t *testing.T) {
	yes, no := true, false
	spec := validity.JudgeSpec{Ollama: "qwen3:14b", Prompt: PromptVersion()}
	if err := Check(spec); err == nil {
		t.Fatal("a qwen3 judge without the reasoning setting accepted")
	}
	for _, setting := range []*bool{&yes, &no} {
		spec.Reasoning = setting
		if err := Check(spec); err != nil {
			t.Fatalf("Check() = %v", err)
		}
	}
	llama := validity.JudgeSpec{Ollama: "llama3.1:8b", Prompt: PromptVersion(), Reasoning: &yes}
	if err := Check(llama); err == nil {
		t.Fatal("reasoning asked of a judge that cannot")
	}
}
