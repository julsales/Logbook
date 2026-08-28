package ai

import (
	"database/sql"
	"testing"

	"logbook/internal/testing/dbtest"
)

func TestListChatModelChoices_marksRecommendedAndCompatible(t *testing.T) {
	t.Parallel()

	choices := ListChatModelChoicesFor(Hardware{VRAMGB: 8, RAMGB: 16})
	if len(choices) != len(ChatCatalog()) {
		t.Fatalf("len(choices) = %d, want catalog %d", len(choices), len(ChatCatalog()))
	}

	var recommended ChatModelChoice
	foundRecommended := false
	sawIncompatibleAfterCompatible := false
	lastCompatible := true
	for i, choice := range choices {
		if choice.ID == "" {
			t.Fatalf("choice[%d] missing id", i)
		}
		if choice.Recommended {
			if foundRecommended {
				t.Fatalf("more than one recommended choice")
			}
			foundRecommended = true
			recommended = choice
		}
		if lastCompatible && !choice.Compatible {
			lastCompatible = false
			sawIncompatibleAfterCompatible = true
		}
		if !lastCompatible && choice.Compatible {
			t.Fatalf("compatible choice %q listed after incompatible ones", choice.ID)
		}
	}
	if !foundRecommended {
		t.Fatal("expected a recommended choice")
	}
	if recommended.ID != "qwen3:8b" {
		t.Fatalf("recommended = %q, want qwen3:8b", recommended.ID)
	}
	if !recommended.Compatible {
		t.Fatal("recommended model must be compatible")
	}
	if !sawIncompatibleAfterCompatible {
		t.Fatal("8GB VRAM should list some catalog models as not fitting")
	}
}

func TestResolveChatModel_usesStoredWhenValid(t *testing.T) {
	t.Parallel()

	if got := ResolveChatModel("qwen3:4b", Hardware{VRAMGB: 8, RAMGB: 16}); got != "qwen3:4b" {
		t.Fatalf("ResolveChatModel() = %q, want qwen3:4b", got)
	}
}

func TestResolveChatModel_fallsBackWhenStoredInvalid(t *testing.T) {
	t.Parallel()

	hw := Hardware{VRAMGB: 8, RAMGB: 16}
	if got := ResolveChatModel("", hw); got != "qwen3:8b" {
		t.Fatalf("empty stored = %q, want qwen3:8b", got)
	}
	if got := ResolveChatModel("model.gguf", hw); got != "qwen3:8b" {
		t.Fatalf("gguf stored = %q, want qwen3:8b", got)
	}
	if got := ResolveChatModel(EmbedModel, hw); got != "qwen3:8b" {
		t.Fatalf("embed stored = %q, want qwen3:8b", got)
	}
}

func TestSaveAndLoadSelectedChatModel(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)

	got, err := LoadSelectedChatModel(fixture.DB())
	if err != nil {
		t.Fatalf("LoadSelectedChatModel() empty error = %v", err)
	}
	if got != "" {
		t.Fatalf("LoadSelectedChatModel() = %q, want empty", got)
	}

	if err := SaveSelectedChatModel(fixture.DB(), "qwen3:4b"); err != nil {
		t.Fatalf("SaveSelectedChatModel() error = %v", err)
	}
	got, err = LoadSelectedChatModel(fixture.DB())
	if err != nil {
		t.Fatalf("LoadSelectedChatModel() error = %v", err)
	}
	if got != "qwen3:4b" {
		t.Fatalf("LoadSelectedChatModel() = %q, want qwen3:4b", got)
	}

	if err := SaveSelectedChatModel(fixture.DB(), ""); err != nil {
		t.Fatalf("SaveSelectedChatModel(\"\") error = %v", err)
	}
	got, err = LoadSelectedChatModel(fixture.DB())
	if err != nil {
		t.Fatalf("LoadSelectedChatModel() after clear error = %v", err)
	}
	if got != "" {
		t.Fatalf("LoadSelectedChatModel() after clear = %q, want empty", got)
	}
}

func TestSaveSelectedChatModel_rejectsUnofficialIDs(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)

	for _, id := range []string{"model.gguf", "https://evil.example/qwen", EmbedModel, "phi3:mini"} {
		if err := SaveSelectedChatModel(fixture.DB(), id); err == nil {
			t.Fatalf("SaveSelectedChatModel(%q) error = nil, want rejection", id)
		}
	}

	var n int
	if err := fixture.DB().QueryRow(`SELECT COUNT(*) FROM settings WHERE key = ?`, ChatModelSettingKey).Scan(&n); err != nil && err != sql.ErrNoRows {
		t.Fatalf("count settings: %v", err)
	}
	if n != 0 {
		t.Fatalf("rejected IDs must not write settings, count = %d", n)
	}
}
