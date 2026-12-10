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
	"slices"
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
	//go:embed prompt/instructions_blind.txt
	instructionsBlind string
	//go:embed prompt/schema_blind.json
	schemaBlind []byte
)

var areaLabels = map[enem.Area]string{
	enem.AreaMatematica: "Matemática",
	enem.AreaNatureza:   "Ciências da Natureza",
	enem.AreaHumanas:    "Ciências Humanas",
	enem.AreaLinguagens: "Linguagens",
}

// SystemPrompt is the system message of a judge request.
func SystemPrompt() string { return system }

// Schema is the JSON schema the judge's answer must follow, as written: the
// model answers the fields in this order, judging each alternative first.
func Schema() json.RawMessage { return slices.Clone(schema) }

// BlindInstructions is the system prompt of a blind judge request (without
// showing the generator's answer key).
func BlindInstructions() string { return instructionsBlind }

// BlindSchema is the compact JSON schema of a blind judge answer.
func BlindSchema() json.RawMessage { return slices.Clone(schemaBlind) }

// UserMessage puts the trusted instructions before the delimited document.
func UserMessage(document string) string {
	clean := strings.NewReplacer(documentBegin, "", documentEnd, "")
	return clean.Replace(instructions) + "\n\n" + documentBegin + "\n" + clean.Replace(document) + "\n" + documentEnd
}

// BlindUserMessage puts the blind instructions before the delimited document,
// matching Logbook-ML juiz.py (--cego) and openrouter.py byte for byte.
func BlindUserMessage(document string) string {
	clean := strings.NewReplacer(documentBegin, "", documentEnd, "")
	return clean.Replace(instructionsBlind) + "\n\n" + documentBegin + "\n" + clean.Replace(document) + "\n" + documentEnd
}

// Document shows the judge the base question with its key and the derived one
// with the key the generator marked, byte for byte as Logbook-ML writes it.
func Document(base enem.Question, pair derived.Pair) string {
	label, ok := areaLabels[base.Area]
	if !ok {
		label = string(base.Area)
	}
	return fmt.Sprintf("Área: %s\n\nQuestão-base:\n%s\n%sGabarito da questão-base: %s\n\nQuestão derivada:\nComando: %s\n%sGabarito marcado pelo modelo: %s\n",
		label, base.Stem, lettered(base.Alternatives), base.AnswerKey,
		pair.Question, lettered(pair.Alternatives), pair.Key)
}

// BlindDocument formats the base and derived question without the generator's
// answer key, byte for byte as Logbook-ML juiz.documento(..., cego=True) does.
func BlindDocument(base enem.Question, pair derived.Pair) string {
	baseText, baseCmd := validity.SplitStem(base.Stem)
	if baseText == "" {
		baseText = base.Stem
	}
	altsBase := strings.TrimSuffix(lettered(base.Alternatives), "\n")
	stripped := make([]string, len(pair.Alternatives))
	for i, a := range pair.Alternatives {
		stripped[i] = validity.StripOptionLabel(a)
	}
	altsDerived := strings.TrimSuffix(lettered(stripped), "\n")
	return fmt.Sprintf(
		"Área: %s\n\nTexto-base:\n%s\n\nQuestão-base original (apenas para conferir mesmo_conteudo e independência):\nComando-base: %s\n%s\nGabarito da base: %s\n\nQuestão derivada (SEM gabarito — resolva às cegas):\nComando: %s\n%s\n",
		string(base.Area), baseText, baseCmd, altsBase, base.AnswerKey, pair.Question, altsDerived,
	)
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
