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
)

// Installed reports whether the Socratic model is among the installed Ollama tags.
func Installed(installed []string) bool {
	for _, name := range installed {
		if strings.EqualFold(name, ModelID) {
			return true
		}
	}
	return false
}

// ChatModel returns the model a chat turn in mode must use: the Socratic
// model in Socratic mode when it is installed, otherwise the selected one.
// Without the Socratic model, Socratic mode keeps working with the selected
// chat model and the current Socratic instruction (ADR 0030).
func ChatModel(mode, selected string, installed []string) (string, error) {
	if mode != Mode || !Installed(installed) {
		return selected, nil
	}
	return ModelID, nil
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
