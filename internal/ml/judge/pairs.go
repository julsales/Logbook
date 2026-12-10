package judge

import (
	"slices"
	"strings"

	"logbook/internal/ai"
)

// minJudgeGB is an 8B model's download. Judges of 3 to 4B gave no reliable
// signal on the human labels, so none of them runs (ADR 0064).
const minJudgeGB = 4.9

// minRAMGB is the minimum requirement, 16 GB of RAM, as a computer reports it:
// the system and an integrated video chip keep part of it, while a 12 GB one
// never reports this much.
const minRAMGB = 13

// minModelGB is what any computer above that minimum holds, whatever the
// estimate of a model's memory says at the edge: enough for an 8B or gemma4:e4b judge.
const minModelGB = 8

// Pick is the judge of one generator on one computer.
type Pick struct {
	// Model is empty when no judge with a classifier can run.
	Model string
	// TooLarge names a judge of another family that has a classifier but does
	// not fit this computer's memory, when Model is empty.
	TooLarge string
	// BelowMinimum is set, with Model empty, when this computer's memory is
	// what stands in the way: under 16 GB of RAM, or too little for TooLarge.
	BelowMinimum bool
}

// For picks the judge of generator, the model the student selected, among the
// judges the ENEM model has a classifier for, in its order of preference. It
// is never of the generator's family, which is lenient with its own questions,
// never smaller than 8B. The computer needs 16 GB of RAM, and the judge has to
// fit on its own, since it is loaded alone (ADR 0064).
func For(generator string, available []string, hw ai.Hardware) Pick {
	if hw.RAMGB < minRAMGB {
		return Pick{BelowMinimum: true}
	}
	var pick Pick
	for _, candidate := range available {
		if Family(candidate) == Family(generator) || tooWeak(candidate) {
			continue
		}
		if fits(candidate, hw) {
			return Pick{Model: candidate}
		}
		if pick.TooLarge == "" {
			pick.TooLarge = candidate
		}
	}
	pick.BelowMinimum = pick.TooLarge != ""
	return pick
}

// canReason reports a judge family with a reasoning mode.
func canReason(modelID string) bool {
	return strings.HasPrefix(modelID, "qwen3") || strings.HasPrefix(modelID, "gemma4")
}

// NeedGB is the memory modelID needs loaded as a judge. A judge that can
// reason is counted with the longer window reasoning takes.
func NeedGB(modelID string) float64 {
	if canReason(modelID) {
		return ai.LoadGBAt(modelID, ai.ReasoningJudgeContextTokens)
	}
	return ai.LoadGB(modelID)
}

// fits accepts a model that fits the video memory or the share of RAM the app
// lets a model use without one (Ollama splits it between the two), on a
// computer that already meets the minimum.
func fits(modelID string, hw ai.Hardware) bool {
	need := NeedGB(modelID)
	return need > 0 && need <= max(hw.VRAMGB, max(hw.RAMGB/2, minModelGB))
}

// tooWeak reports a catalog model smaller than 8B.
func tooWeak(modelID string) bool {
	return slices.ContainsFunc(ai.ChatCatalog(), func(entry ai.CatalogEntry) bool {
		return entry.ID == modelID && entry.WeightGB < minJudgeGB
	})
}

// Family is the model family of an Ollama id, such as "qwen" for "qwen3:14b"
// and for a Qwen fine-tune pulled from Hugging Face.
func Family(modelID string) string {
	name, _, _ := strings.Cut(strings.ToLower(modelID[strings.LastIndex(modelID, "/")+1:]), ":")
	for _, family := range []string{"qwen", "llama", "gemma", "mistral", "ministral"} {
		if strings.Contains(name, family) {
			return strings.Replace(family, "ministral", "mistral", 1)
		}
	}
	return name
}
