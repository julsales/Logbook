// Package judge asks local models to check an ENEM sibling question, with the
// same prompt and the same reading of the answer as Logbook-ML
// src/enem/juiz.py, which the classifier is trained on. The files under
// prompt/ are copied from there and testdata/juiz-golden.json is written by
// that code, so a difference shows up in the tests.
package judge

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/validity"
)

// The judge has its own system prompt: the app's chat prompt and its output
// language directive would change what the training saw.
const (
	documentBegin = "BEGIN_NOTE_DOCUMENT"
	documentEnd   = "END_NOTE_DOCUMENT"
)

var (
	//go:embed prompt/system.txt
	system string
	//go:embed prompt/instructions.txt
	instructions string
	//go:embed prompt/schema.json
	schema []byte
)

var areaLabels = map[enem.Area]string{
	enem.AreaMatematica: "Matemática",
	enem.AreaNatureza:   "Ciências da Natureza",
	enem.AreaHumanas:    "Ciências Humanas",
	enem.AreaLinguagens: "Linguagens",
}

// SystemPrompt is the system message of a judge request.
func SystemPrompt() string { return system }

// Schema is the JSON schema the judge's answer must follow.
func Schema() map[string]any {
	var out map[string]any
	if err := json.Unmarshal(schema, &out); err != nil {
		panic("judge: invalid embedded schema: " + err.Error())
	}
	return out
}

// UserMessage puts the trusted instructions before the delimited document.
func UserMessage(document string) string {
	clean := strings.NewReplacer(documentBegin, "", documentEnd, "")
	return clean.Replace(instructions) + "\n\n" + documentBegin + "\n" + clean.Replace(document) + "\n" + documentEnd
}

// Document shows the judge the base question with its key and the derived one
// with the key the generator marked, its alternatives in the training style.
func Document(base enem.Question, pair derived.Pair) string {
	label, ok := areaLabels[base.Area]
	if !ok {
		label = string(base.Area)
	}
	return fmt.Sprintf("Área: %s\n\nQuestão-base:\n%s\n%sGabarito da questão-base: %s\n\nQuestão derivada:\nComando: %s\n%sGabarito marcado pelo modelo: %s\n",
		label, base.Stem, lettered(base.Alternatives), base.AnswerKey,
		strings.TrimSpace(pair.Question), lettered(validity.TrainingStyle(pair.Alternatives)), pair.Key)
}

func lettered(alternatives []string) string {
	var b strings.Builder
	for i, alternative := range alternatives {
		if i < len(enem.AlternativeLetters) {
			fmt.Fprintf(&b, "%s) %s\n", enem.AlternativeLetters[i], alternative)
		}
	}
	return b.String()
}
