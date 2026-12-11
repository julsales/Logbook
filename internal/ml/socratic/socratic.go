// Package socratic is the Socratic predictive model of the ML track (Front B,
// RF09–RF11 in Logbook-ML docs/specs/ml-track.md): Qwen3-1.7B fine-tuned with QLoRA
// on bilingual ENEM-derived Socratic conversations (Logbook-ML ADRs 0030 and
// 0031), published as a GGUF that Ollama pulls. The app's Socratic mode uses it
// once it is downloaded and otherwise falls back to the selected chat model
// with the current Socratic instruction.
package socratic

import "strings"

const (
	// Mode is the chat mode this model drives (chat.ModeSocratic).
	Mode = "socratic"
	// ModelID is the Ollama tag of the published fine-tuned model.
	ModelID = "hf.co/julsales/logbook-socratic-qwen3-1.7b:Q4_K_M"
	// BaseModel is the same model before fine-tuning: the "without" side of
	// every evaluation.
	BaseModel = "qwen3:1.7b"
	// WeightGB is the approximate size on disk of ModelID.
	WeightGB = 1.1
	// Published turns the download on once the GGUF is published in ModelID's
	// repository (see Logbook-ML docs/README.md, "Publishing the predictive models").
	Published = true
	// RepeatPenalty counters the Modelfile's repeat_penalty=1 so the fine-tuned
	// 1.7B model does not lock into verbatim copy loops across turns.
	RepeatPenalty = 1.15
)

// IsModel reports whether modelID refers to the downloadable Socratic model.
func IsModel(modelID string) bool {
	return strings.EqualFold(strings.TrimSpace(modelID), ModelID)
}

// RepeatPenaltyFor returns the repetition penalty for modelID (0 means model default).
func RepeatPenaltyFor(modelID string) float64 {
	if IsModel(modelID) {
		return RepeatPenalty
	}
	return 0
}

// Installed reports whether the Socratic model is among the installed Ollama tags.
func Installed(installed []string) bool {
	for _, name := range installed {
		if strings.EqualFold(name, ModelID) {
			return true
		}
	}
	return false
}

// ChatModel returns the model a chat turn in mode should use: in Socratic mode
// it defaults empty or Socratic requests to ModelID when installed, honors any
// explicit non-Socratic model the user chose, and returns empty when ModelID is
// requested without being installed so the caller can fall back.
func ChatModel(mode, selected string, installed []string) (string, error) {
	chosen := strings.TrimSpace(selected)
	if mode != Mode {
		return chosen, nil
	}
	if chosen == "" || IsModel(chosen) {
		if Installed(installed) {
			return ModelID, nil
		}
		return "", nil
	}
	return chosen, nil
}

// Status describes the downloadable Socratic model to the UI.
type Status struct {
	ID        string  `json:"id"`
	Published bool    `json:"published"`
	Installed bool    `json:"installed"`
	WeightGB  float64 `json:"weightGB"`
}

// StatusOf reports the model's state given the installed Ollama tags.
func StatusOf(installed []string) Status {
	return Status{ID: ModelID, Published: Published, Installed: Installed(installed), WeightGB: WeightGB}
}
