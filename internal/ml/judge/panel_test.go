package judge

import (
	"slices"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/ml/socratic"
)

func TestEveryGeneratorHasAJudgeOfAnotherFamily(t *testing.T) {
	panel := DefaultPanel()
	catalog := ai.AllowedChatModels()
	for _, generator := range catalog {
		if _, listed := panel.ByGenerator[generator]; !listed {
			t.Errorf("%s has no entry in the pair table", generator)
		}
	}
	for _, generator := range append(slices.Clone(catalog), socratic.ModelID, "some-new-model:7b") {
		judges := panel.For(generator)
		if len(judges) == 0 {
			t.Errorf("%s has no judge", generator)
		}
		for _, judge := range judges {
			if Family(judge) == Family(generator) {
				t.Errorf("%s is judged by %s, of the same family", generator, judge)
			}
			if !slices.Contains(catalog, judge) {
				t.Errorf("judge %s of %s cannot be downloaded by the app", judge, generator)
			}
		}
	}
}

func TestPanelIsConfigurable(t *testing.T) {
	panel := Panel{ByGenerator: map[string][]string{"qwen3:8b": {"llama3.1:8b", "gemma3:4b", "qwen3:14b"}}}
	// A judge of the generator's own family is never run, even if listed.
	if got, want := panel.For("qwen3:8b"), []string{"llama3.1:8b", "gemma3:4b"}; !slices.Equal(got, want) {
		t.Fatalf("For() = %v, want %v", got, want)
	}
}
