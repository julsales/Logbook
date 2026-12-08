package judge

import (
	"slices"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/ml/socratic"
)

func TestEveryGeneratorHasADownloadableJudgeOfAnotherFamily(t *testing.T) {
	catalog := ai.AllowedChatModels()
	for _, generator := range catalog {
		if _, listed := pairs[generator]; !listed {
			t.Errorf("%s has no entry in the pair table", generator)
		}
	}
	for _, generator := range append(slices.Clone(catalog), socratic.ModelID, "some-new-model:7b") {
		for _, trained := range []string{"", "llama3.1:8b", "qwen3:14b"} {
			got := For(generator, trained)
			if Family(got) == Family(generator) || !slices.Contains(catalog, got) {
				t.Errorf("For(%s, %s) = %s, want a catalog model of another family", generator, trained, got)
			}
		}
	}
}

func TestTheTrainedJudgeIsUsedWhenItsFamilyDiffers(t *testing.T) {
	if got := For("gemma3:4b", "llama3.1:8b"); got != "llama3.1:8b" {
		t.Fatalf("For() = %s, want the classifier's judge", got)
	}
	if got := For("llama3.2:3b", "llama3.1:8b"); got != "qwen3:14b" {
		t.Fatalf("For() = %s, want the default pair", got)
	}
}
