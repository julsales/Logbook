package judge

import (
	"strings"

	"logbook/internal/ai"
)

// Pick is the judge of one generator on one computer.
type Pick struct {
	// Model is empty when no judge with a classifier can run.
	Model string
	// TooLarge names a judge of another family that has a classifier but does
	// not fit this computer's memory, when Model is empty.
	TooLarge string
}

// For picks the judge of generator, the model the student selected, among the
// judges the ENEM model has a classifier for, in its order of preference. It
// is never of the generator's family, which is lenient with its own questions,
// and it has to fit the memory (ADR 0064).
func For(generator string, available []string, hw ai.Hardware) Pick {
	var pick Pick
	for _, candidate := range available {
		if Family(candidate) == Family(generator) {
			continue
		}
		if ai.FitsMemory(candidate, hw) {
			return Pick{Model: candidate}
		}
		if pick.TooLarge == "" {
			pick.TooLarge = candidate
		}
	}
	return pick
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
