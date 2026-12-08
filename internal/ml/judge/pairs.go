package judge

import "strings"

const (
	// llamaJudge checks the Qwen generators, which cannot judge themselves.
	llamaJudge = "llama3.1:8b"
	// qwenJudge checks the other generators.
	qwenJudge = "qwen3:14b"
)

// pairs is the default judge of each generator, always of another family
// (ADR 0064).
var pairs = map[string]string{
	"qwen3:30b":   llamaJudge,
	"qwen3:14b":   llamaJudge,
	"qwen3:8b":    llamaJudge,
	"qwen3:4b":    llamaJudge,
	"qwen3:1.7b":  llamaJudge,
	"qwen2.5:14b": llamaJudge,
	"qwen2.5:7b":  llamaJudge,
	"qwen2.5:3b":  llamaJudge,
	"llama3.1:8b": qwenJudge,
	"llama3.2:3b": qwenJudge,
	"gemma3:4b":   qwenJudge,
	"mistral:7b":  qwenJudge,
}

// For picks the one judge of generator: the judge the classifier was trained
// with, unless it is of the generator's own family, which is lenient with its
// own questions; then the generator's default pair.
func For(generator, trained string) string {
	family := Family(generator)
	if trained != "" && Family(trained) != family {
		return trained
	}
	if paired, ok := pairs[generator]; ok {
		return paired
	}
	if family == Family(qwenJudge) {
		return llamaJudge
	}
	return qwenJudge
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
