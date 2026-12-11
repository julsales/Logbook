package socratic

import "testing"

func TestChatModelDefaultsToSocraticModelAndHonorsExplicitChoice(t *testing.T) {
	installed := []string{"qwen3:8b", ModelID}
	got, err := ChatModel("socratic", "", installed)
	if err != nil || got != ModelID {
		t.Fatalf("socratic mode with empty selection = %q, %v; want the Socratic model", got, err)
	}
	got, err = ChatModel("socratic", ModelID, installed)
	if err != nil || got != ModelID {
		t.Fatalf("socratic mode with Socratic model = %q, %v; want the Socratic model", got, err)
	}
	got, err = ChatModel("socratic", "qwen3:8b", installed)
	if err != nil || got != "qwen3:8b" {
		t.Fatalf("socratic mode with explicit general model = %q, %v; want qwen3:8b", got, err)
	}
	got, err = ChatModel("ask", "qwen3:8b", installed)
	if err != nil || got != "qwen3:8b" {
		t.Fatalf("ask mode = %q, %v; want the selected model untouched", got, err)
	}
}

func TestSocraticModeFallsBackToTheSelectedModelWithoutTheDownload(t *testing.T) {
	got, err := ChatModel("socratic", "qwen3:8b", []string{"qwen3:8b"})
	if err != nil || got != "qwen3:8b" {
		t.Fatalf("socratic mode without the model = %q, %v; want the selected model", got, err)
	}
	got, err = ChatModel("socratic", ModelID, []string{"qwen3:8b"})
	if err != nil || got != "" {
		t.Fatalf("socratic mode requesting uninstalled Socratic model = %q, %v; want empty for fallback", got, err)
	}
}

func TestRepeatPenaltyAppliesOnlyToTheSocraticModel(t *testing.T) {
	if got := RepeatPenaltyFor(ModelID); got != RepeatPenalty {
		t.Fatalf("RepeatPenaltyFor(ModelID) = %v, want %v", got, RepeatPenalty)
	}
	if got := RepeatPenaltyFor("gemma3:4b"); got != 0 {
		t.Fatalf("RepeatPenaltyFor(gemma3:4b) = %v, want 0", got)
	}
	if !IsModel(ModelID) || IsModel("gemma3:4b") {
		t.Fatal("IsModel must match only the Socratic model")
	}
}

func TestInstalledMatchesOllamaTags(t *testing.T) {
	if !Installed([]string{ModelID}) {
		t.Fatal("exact tag not seen as installed")
	}
	if Installed([]string{BaseModel}) {
		t.Fatal("the base model must not count as the Socratic model")
	}
}
