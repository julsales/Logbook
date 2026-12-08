package judge

import (
	"slices"
	"strings"

	"logbook/internal/ai"
)

// minJudgeGB is an 8B model's download. Judges of 3 to 4B gave no reliable
// signal on the human labels, so none of them runs (ADR 0064).
const minJudgeGB = 4.9

// SmallestJudge sets the minimum requirements: a computer that cannot load it
// alone cannot check new questions.
const SmallestJudge = "llama3.1:8b"

// Pick is the judge of one generator on one computer.
type Pick struct {
	// Model is empty when no judge with a classifier can run.
	Model string
	// TooLarge names a judge of another family that has a classifier but does
	// not fit this computer's memory, when Model is empty.
	TooLarge string
	// BelowMinimum is set, with Model empty, when this computer's memory is
	// what stands in the way.
	BelowMinimum bool
}

// For picks the judge of generator, the model the student selected, among the
// judges the ENEM model has a classifier for, in its order of preference. It
// is never of the generator's family, which is lenient with its own questions,
// never smaller than 8B, and it has to fit the memory on its own, since it is
// loaded alone (ADR 0064).
func For(generator string, available []string, hw ai.Hardware) Pick {
	var pick Pick
	for _, candidate := range available {
		if Family(candidate) == Family(generator) || tooWeak(candidate) {
			continue
		}
		if ai.FitsMemory(candidate, hw) {
			return Pick{Model: candidate}
		}
		if pick.TooLarge == "" {
			pick.TooLarge = candidate
		}
	}
	pick.BelowMinimum = pick.TooLarge != "" || !ai.FitsMemory(SmallestJudge, hw)
	return pick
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
