package judge

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/validity"
)

// Features names one verdict for the classifier, with the values of Logbook-ML
// src/enem/atributos_juiz.py. A nil verdict (the judge failed) is all zeros
// with juiz_sem_veredito set. key is the letter the generator marked.
func Features(v *Verdict, key string) map[string]float64 {
	features := make(map[string]float64, len(validity.JudgeNames))
	for _, name := range validity.JudgeNames {
		features[name] = 0
	}
	if v == nil {
		features["juiz_sem_veredito"] = 1
		return features
	}
	features["juiz_consistente_gabarito"] = number(v.Criteria.ConsistentKey)
	features["juiz_mesmo_conteudo"] = number(v.Criteria.SameContent)
	features["juiz_independente"] = number(v.Criteria.Standalone)
	features["juiz_resposta_unica"] = number(v.Criteria.SingleAnswer)
	features["juiz_concorda_comando"] = number(v.CommandAgrees)
	features["juiz_mantem_area"] = number(v.KeepsArea)
	features["juiz_copia_texto"] = number(v.CopiedText)
	features["juiz_qualidade"] = float64(v.Quality) / 3
	features["juiz_n_corretas"] = float64(len(v.Correct)) / derived.Alternatives
	features["juiz_chave_correta"] = number(slices.Contains(v.Correct, strings.ToUpper(strings.TrimSpace(key))))
	return features
}

func number(ok bool) float64 {
	if ok {
		return 1
	}
	return 0
}

// PromptVersion is how Logbook-ML names the standard judge instructions.
func PromptVersion() string {
	return promptHash(instructions)
}

// BlindPromptVersion is how Logbook-ML names the blind judge instructions.
func BlindPromptVersion() string {
	return promptHash(instructionsBlind)
}

// PromptVersionFor returns the prompt hash for standard or blind mode.
func PromptVersionFor(blind bool) string {
	if blind {
		return BlindPromptVersion()
	}
	return PromptVersion()
}

func promptHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])[:12]
}

// Check refuses a model whose judge this build cannot run as it was trained:
// other instructions, a judge the app cannot download, or no word on whether a
// reasoning judge reasoned.
func Check(spec validity.JudgeSpec) error {
	wantPrompt := PromptVersionFor(spec.Blind)
	if spec.Prompt != wantPrompt {
		return fmt.Errorf("the model was trained with judge prompt %q and this build sends %q", spec.Prompt, wantPrompt)
	}
	if err := ai.ValidateModelID(spec.Ollama); err != nil {
		return fmt.Errorf("the model's judge %q is not a model this build can download: %w", spec.Ollama, err)
	}
	if canReason(spec.Ollama) && spec.Reasoning == nil {
		return fmt.Errorf("the model does not say whether %s reasoned when it judged the training questions", spec.Ollama)
	}
	if !canReason(spec.Ollama) && spec.Reasoning != nil && *spec.Reasoning {
		return fmt.Errorf("the model asks %s to reason, which it cannot", spec.Ollama)
	}
	return nil
}
