package ai

// Hardware describes injected VRAM/RAM capacity in gigabytes.
// VRAMGB of 0 means CPU-only inference; RAM is then the budget source.
type Hardware struct {
	VRAMGB float64
	RAMGB  float64
}

// Recommendation is the hardware-aware model selection result.
type Recommendation struct {
	ChatModel     string
	AlternateChat []string
	EmbedModel    string
	Compatible    []string
}

// Recommend selects official chat models that fit the injected memory budget.
// Compatible models are sorted by tool-calling rank, then by weight.
func Recommend(h Hardware) Recommendation { return RecommendForLanguage(h, "") }

func RecommendForLanguage(h Hardware, language string) Recommendation {
	fits := compatibleEntries(h)
	sortCatalogForLanguage(fits, language)
	rec := Recommendation{EmbedModel: EmbedModel}
	if len(fits) == 0 {
		rec.ChatModel = smallestCatalogEntry().ID
		return rec
	}
	rec.ChatModel = fits[0].ID
	rec.Compatible = idsOf(fits)
	if len(fits) > 1 {
		rec.AlternateChat = idsOf(fits[1:])
	}
	return rec
}

func compatibleEntries(h Hardware) []CatalogEntry {
	budget := memoryBudgetGB(h)
	var fits []CatalogEntry
	for _, entry := range chatCatalog {
		if estimatedLoadGB(entry) <= budget {
			fits = append(fits, entry)
		}
	}
	sortCatalog(fits)
	return fits
}

func idsOf(entries []CatalogEntry) []string {
	out := make([]string, len(entries))
	for i, entry := range entries {
		out[i] = entry.ID
	}
	return out
}

// LoadGB estimates the memory the catalog model modelID needs once loaded; 0
// when it is not in the catalog.
func LoadGB(modelID string) float64 {
	entry, ok := catalogEntry(modelID)
	if !ok {
		return 0
	}
	return estimatedLoadGB(entry)
}

// LoadGBAt estimates the memory modelID needs loaded with a window of tokens:
// weights, KV cache and buffers, as AutoContextTokens counts them. 0 when the
// model is unknown.
func LoadGBAt(modelID string, tokens int) float64 {
	entry, ok := catalogEntry(modelID)
	info, known := modelContexts[modelID]
	if !ok || !known {
		return 0
	}
	return entry.WeightGB + float64(tokens*info.kvBytesPerToken)/(1<<30) + contextOverheadGB
}

// FitsMemory reports whether the catalog model modelID can be loaded in h's
// memory budget, by the estimate Recommend uses.
func FitsMemory(modelID string, h Hardware) bool {
	entry, ok := catalogEntry(modelID)
	return ok && estimatedLoadGB(entry) <= memoryBudgetGB(h)
}

// estimatedLoadGB estimates the runtime memory a catalog model needs at the
// app's minimum context window (MinContextTokens): weights plus its f16 KV
// cache plus contextOverheadGB for compute buffers and embeddings. Matches
// AutoContextTokens so a recommended model fits in GPU memory instead of
// spilling layers onto CPU.
func estimatedLoadGB(entry CatalogEntry) float64 {
	if info, ok := modelContexts[entry.ID]; ok {
		kvGB := float64(MinContextTokens*info.kvBytesPerToken) / (1 << 30)
		return entry.WeightGB + kvGB + contextOverheadGB
	}
	return entry.WeightGB*1.10 + 0.2
}

func memoryBudgetGB(h Hardware) float64 {
	if h.VRAMGB >= 1 {
		return h.VRAMGB
	}
	if h.RAMGB <= 0 {
		return 0
	}
	return h.RAMGB * 0.5
}

// memoryBudgetSource names where memoryBudgetGB comes from: the graphics
// card when there is one, otherwise half of the system memory.
func memoryBudgetSource(h Hardware) string {
	if h.VRAMGB >= 1 {
		return "gpu"
	}
	return "ram"
}
