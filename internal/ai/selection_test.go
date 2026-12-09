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

func TestListDownloadableModels_marksInstalledAndIncludesEmbed(t *testing.T) {
	t.Parallel()

	models := ListDownloadableModelsFor(Hardware{VRAMGB: 8, RAMGB: 16}, []string{"qwen3:8b", "nomic-embed-text:latest"})
	if len(models) != len(ChatCatalog())+1 {
		t.Fatalf("len = %d, want catalog+embed %d", len(models), len(ChatCatalog())+1)
	}

	var embed DownloadableModel
	var rec DownloadableModel
	foundEmbed := false
	foundRec := false
	for _, model := range models {
		if model.ID == "" {
			t.Fatal("downloadable model missing id")
		}
		if model.ID == EmbedModel {
			foundEmbed = true
			embed = model
		}
		if model.Recommended {
			if foundRec {
				t.Fatal("more than one recommended downloadable model")
			}
			foundRec = true
			rec = model
		}
	}
	if !foundEmbed {
		t.Fatal("expected nomic-embed-text in the download list")
	}
	if !embed.Embed || !embed.Installed {
		t.Fatalf("embed = %+v, want Embed+Installed", embed)
	}
	if rec.ID != "qwen3:8b" || !rec.Installed || rec.Embed {
		t.Fatalf("recommended = %+v, want installed qwen3:8b", rec)
	}
	if rec.WeightGB != 5.2 {
		t.Fatalf("recommended WeightGB = %v, want 5.2", rec.WeightGB)
	}
	if embed.WeightGB <= 0 {
		t.Fatalf("embed WeightGB = %v, want a positive size", embed.WeightGB)
	}
}

func TestListDownloadableModelsFor_carriesPlainSummaries(t *testing.T) {
	t.Parallel()

	models := ListDownloadableModelsFor(Hardware{VRAMGB: 8, RAMGB: 16}, nil)
	if len(models) == 0 {
		t.Fatal("ListDownloadableModelsFor() returned no models")
	}
	for _, model := range models {
		if model.Summary == "" {
			t.Fatalf("model %q has no summary", model.ID)
		}
	}
}

func TestMarkInstalledChoices_flagsOnlyWhatIsOnDisk(t *testing.T) {
	t.Parallel()

	choices := ListChatModelChoicesFor(Hardware{VRAMGB: 8, RAMGB: 16})
	if len(choices) < 2 {
		t.Fatalf("ListChatModelChoicesFor() returned %d choices, want at least 2", len(choices))
	}
	marked := MarkInstalledChoices(choices, []string{choices[0].ID})

	if !marked[0].Installed {
		t.Fatalf("choice %q should be marked installed", marked[0].ID)
	}
	if marked[1].Installed {
		t.Fatalf("choice %q should not be marked installed", marked[1].ID)
	}
	if choices[0].Installed {
		t.Fatal("MarkInstalledChoices must not mutate its input")
	}
}

func TestListChatModelChoicesFor_carriesSummaryAndSize(t *testing.T) {
	t.Parallel()

	choices := ListChatModelChoicesFor(Hardware{VRAMGB: 8, RAMGB: 16})
	if len(choices) == 0 {
		t.Fatal("ListChatModelChoicesFor() returned no choices")
	}
	for _, choice := range choices {
		if choice.Summary == "" {
			t.Fatalf("choice %q has no summary", choice.ID)
		}
		if choice.WeightGB <= 0 {
			t.Fatalf("choice %q has no weight", choice.ID)
		}
	}
}

func TestResolveChatModelForLanguage_trimsStoredAndFallsBackPerLanguage(t *testing.T) {
	t.Parallel()

	hw := Hardware{VRAMGB: 8, RAMGB: 16}
	if got := ResolveChatModelForLanguage("  qwen3:4b ", hw, "pt"); got != "qwen3:4b" {
		t.Fatalf("ResolveChatModelForLanguage() = %q, want trimmed stored model", got)
	}
	want := RecommendForLanguage(hw, "ja").ChatModel
	if got := ResolveChatModelForLanguage("", hw, "ja"); got != want {
		t.Fatalf("ResolveChatModelForLanguage() = %q, want language recommendation %q", got, want)
	}
}

func TestEveryCatalogModelDocumentsEnglish(t *testing.T) {
	t.Parallel()

	for _, entry := range ChatCatalog() {
		if !supportsLanguage(entry, "en") {
			t.Errorf("%s: English support not documented", entry.ID)
		}
	}
}

// A 16 GB graphics card with 31 GB of system memory: the budget is the card,
// qwen3:14b (9.3 GB weights + 1.25 GB 8k KV cache + 1.0 GB overhead ≈ 11.6 GB)
// is the best model that fits and qwen3:30b (≈ 20.8 GB loaded) does not fit.
func TestChatModelChoicesSayWhyAModelFits(t *testing.T) {
	choices := ListChatModelChoicesFor(Hardware{VRAMGB: 16, RAMGB: 31})
	byID := map[string]ChatModelChoice{}
	for _, choice := range choices {
		byID[choice.ID] = choice
		if choice.BudgetSource != "gpu" || choice.BudgetGB != 16 {
			t.Fatalf("%s: budget = %v GB from %q, want 16 GB from gpu", choice.ID, choice.BudgetGB, choice.BudgetSource)
		}
		if choice.Compatible != (choice.NeedsGB <= choice.BudgetGB) {
			t.Fatalf("%s: compatible = %v with %v GB needed of %v", choice.ID, choice.Compatible, choice.NeedsGB, choice.BudgetGB)
		}
	}
	best := byID["qwen3:14b"]
	if !best.Recommended || !best.Compatible || best.NeedsGB < 11.5 || best.NeedsGB > 11.6 {
		t.Fatalf("qwen3:14b = %+v, want the recommended fit at about 11.6 GB", best)
	}
	if big := byID["qwen3:30b"]; big.Compatible || big.Recommended || big.NeedsGB <= 16 {
		t.Fatalf("qwen3:30b = %+v, want it not to fit in 16 GB", big)
	}
}

// Without a graphics card the budget is half of the system memory.
func TestChatModelChoicesBudgetFromSystemMemory(t *testing.T) {
	choices := ListChatModelChoicesFor(Hardware{RAMGB: 16})
	if len(choices) == 0 {
		t.Fatal("no choices")
	}
	if choices[0].BudgetSource != "ram" || choices[0].BudgetGB != 8 {
		t.Fatalf("budget = %v GB from %q, want 8 GB from ram", choices[0].BudgetGB, choices[0].BudgetSource)
	}
}

func TestDownloadableModelsCarryTheFitFigures(t *testing.T) {
	for _, model := range ListDownloadableModelsFor(Hardware{VRAMGB: 16, RAMGB: 31}, nil) {
		if model.Embed {
			if model.BudgetGB != 0 || model.NeedsGB != 0 {
				t.Fatalf("embed model carries fit figures: %+v", model)
			}
			continue
		}
		if model.BudgetSource != "gpu" || model.BudgetGB != 16 || model.NeedsGB <= model.WeightGB {
			t.Fatalf("%s = %+v, want 16 GB from gpu and a load above its weight", model.ID, model)
		}
	}
}
