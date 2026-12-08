package judge

import (
	"slices"
	"strings"
)

const (
	// qwenJudge is the measured judge: alone it reaches test AUC 0.68 against
	// 0.57 for the model without judges (ADR 0064).
	qwenJudge = "qwen3:14b"
	// llamaJudge checks the Qwen generators, which cannot judge themselves.
	llamaJudge = "llama3.1:8b"
)

// Panel pairs each generator model with the judges that check its questions.
type Panel struct {
	ByGenerator map[string][]string
}

// DefaultPanel is one judge per generator, always of another model family.
func DefaultPanel() Panel {
	return Panel{ByGenerator: map[string][]string{
		"qwen3:30b":   {llamaJudge},
		"qwen3:14b":   {llamaJudge},
		"qwen3:8b":    {llamaJudge},
		"qwen3:4b":    {llamaJudge},
		"qwen3:1.7b":  {llamaJudge},
		"qwen2.5:14b": {llamaJudge},
		"qwen2.5:7b":  {llamaJudge},
		"qwen2.5:3b":  {llamaJudge},
		"llama3.1:8b": {qwenJudge},
		"llama3.2:3b": {qwenJudge},
		"gemma3:4b":   {qwenJudge},
		"mistral:7b":  {qwenJudge},
	}}
}

// For returns the judges of generator, leaving out its own family. A model
// that is not in the table gets the default judge of another family.
func (p Panel) For(generator string) []string {
	family := Family(generator)
	judges := slices.DeleteFunc(slices.Clone(p.ByGenerator[generator]), func(judge string) bool {
		return Family(judge) == family
	})
	if len(judges) > 0 {
		return judges
	}
	if family == Family(qwenJudge) {
		return []string{llamaJudge}
	}
	return []string{qwenJudge}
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
