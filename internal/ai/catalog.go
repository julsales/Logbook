package ai

import "slices"

// CatalogEntry is one official Ollama chat model Logbook may recommend or pull.
type CatalogEntry struct {
	ID          string
	WeightGB    float64
	ToolCalling int
	// Summary is one plain sentence about what the model is good for, so the
	// Settings list does not ask students to decode raw Ollama tags.
	Summary        string
	Languages      []string
	LanguageSource string
}

// chatCatalog is the built-in official-library set. Sizes are the default
// Ollama tag footprints (Q4_K_M-class). ToolCalling is Logbook's preference
// rank for local tool/function calling, not a copied vendor score.
//
// Qwen3 is preferred: Ollama marks the family with tools, and the Qwen3
// launch notes emphasize agent/tool use. Qwen2.5 stays as a strong
// tools-capable fallback. Llama 3.1/3.2 remain for compatibility. Gemma 3
// and base Mistral 7B are kept valid but ranked lower.
var qwenLanguages = []string{"en", "pt", "es", "fr", "de", "it", "zh", "ja"}
var llamaLanguages = []string{"en", "pt", "es", "fr", "de", "it"}
var gemma4Languages = []string{"en", "pt", "es", "fr", "de", "it"}

// Gemma 3 and Mistral 7B docs establish English but no per-language list.
var englishOnly = []string{"en"}

var chatCatalog = []CatalogEntry{
	{Languages: qwenLanguages, LanguageSource: "https://qwenlm.github.io/blog/qwen3/", ID: "qwen3:30b", WeightGB: 19.0, ToolCalling: 100, Summary: "Deepest reasoning, for workstations"},
	{Languages: qwenLanguages, LanguageSource: "https://qwenlm.github.io/blog/qwen3/", ID: "qwen3:14b", WeightGB: 9.3, ToolCalling: 95, Summary: "Strong reasoning on a roomy machine"},
	{Languages: qwenLanguages, LanguageSource: "https://qwenlm.github.io/blog/qwen3/", ID: "qwen3:8b", WeightGB: 5.2, ToolCalling: 90, Summary: "Balanced study companion"},
	{Languages: qwenLanguages, LanguageSource: "https://qwenlm.github.io/blog/qwen3/", ID: "qwen3:4b", WeightGB: 2.5, ToolCalling: 85, Summary: "Quick answers on a modest machine"},
	{Languages: qwenLanguages, LanguageSource: "https://ollama.com/library/qwen2.5", ID: "qwen2.5:14b", WeightGB: 9.0, ToolCalling: 80, Summary: "Previous generation, still thorough"},
	{Languages: qwenLanguages, LanguageSource: "https://ollama.com/library/qwen2.5", ID: "qwen2.5:7b", WeightGB: 4.7, ToolCalling: 75, Summary: "Previous generation, everyday use"},
	{Languages: qwenLanguages, LanguageSource: "https://ollama.com/library/qwen2.5", ID: "qwen2.5:3b", WeightGB: 1.9, ToolCalling: 70, Summary: "Previous generation, light and fast"},
	{Languages: qwenLanguages, LanguageSource: "https://qwenlm.github.io/blog/qwen3/", ID: "qwen3:1.7b", WeightGB: 1.4, ToolCalling: 65, Summary: "Fastest, best for short questions"},
	{Languages: gemma4Languages, LanguageSource: "https://ai.google.dev/gemma/docs/core/model_card_4", ID: "gemma4:e4b", WeightGB: 6.6, ToolCalling: 60, Summary: "Gemma 4 with reasoning, light cross-family option"},
	{Languages: llamaLanguages, LanguageSource: "https://huggingface.co/meta-llama/Llama-3.1-8B-Instruct", ID: "llama3.1:8b", WeightGB: 4.9, ToolCalling: 55, Summary: "Llama alternative, wordy explanations"},
	{Languages: llamaLanguages, LanguageSource: "https://ollama.com/library/llama3.2", ID: "llama3.2:3b", WeightGB: 2.0, ToolCalling: 40, Summary: "Small Llama, quick recall drills"},
	{Languages: englishOnly, LanguageSource: "https://ai.google.dev/gemma/docs/core/model_card_3", ID: "gemma3:4b", WeightGB: 3.3, ToolCalling: 35, Summary: "Gemma alternative, concise replies"},
	{Languages: englishOnly, LanguageSource: "https://ollama.com/library/mistral", ID: "mistral:7b", WeightGB: 4.4, ToolCalling: 25, Summary: "Mistral alternative, plain prose"},
}

// ChatCatalog returns a copy of the official chat-model catalog.
func ChatCatalog() []CatalogEntry {
	out := make([]CatalogEntry, len(chatCatalog))
	copy(out, chatCatalog)
	for i := range out {
		out[i].Languages = slices.Clone(out[i].Languages)
	}
	return out
}

func catalogEntry(id string) (CatalogEntry, bool) {
	for _, entry := range chatCatalog {
		if entry.ID == id {
			return entry, true
		}
	}
	return CatalogEntry{}, false
}

func smallestCatalogEntry() CatalogEntry {
	smallest := chatCatalog[0]
	for _, entry := range chatCatalog[1:] {
		if entry.WeightGB < smallest.WeightGB {
			smallest = entry
		}
	}
	return smallest
}

func sortCatalog(entries []CatalogEntry) {
	slices.SortStableFunc(entries, func(a, b CatalogEntry) int {
		if a.ToolCalling != b.ToolCalling {
			return b.ToolCalling - a.ToolCalling
		}
		if a.WeightGB > b.WeightGB {
			return -1
		}
		if a.WeightGB < b.WeightGB {
			return 1
		}
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
}
