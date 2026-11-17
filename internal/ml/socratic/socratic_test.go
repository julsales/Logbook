package socratic

import "testing"

func TestChatModelUsesTheSocraticModelOnlyInSocraticMode(t *testing.T) {
	installed := []string{"qwen3:8b", ModelID}
	got, err := ChatModel("socratic", "qwen3:8b", installed)
	if err != nil || got != ModelID {
		t.Fatalf("socratic mode = %q, %v; want the Socratic model", got, err)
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
}

func TestInstalledMatchesOllamaTags(t *testing.T) {
	if !Installed([]string{ModelID}) {
		t.Fatal("exact tag not seen as installed")
	}
	if Installed([]string{BaseModel}) {
		t.Fatal("the base model must not count as the Socratic model")
	}
}
