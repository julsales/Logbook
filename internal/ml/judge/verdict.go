package judge

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"logbook/internal/ml/enem"
)

// minQuality is the lowest quality grade an item passes with.
const minQuality = 2

// Criteria are the four checks the human raters apply.
type Criteria struct {
	ConsistentKey bool `json:"consistente_gabarito"`
	SameContent   bool `json:"mesmo_conteudo"`
	Standalone    bool `json:"independente"`
	SingleAnswer  bool `json:"resposta_unica"`
}

func (c Criteria) all() bool {
	return c.ConsistentKey && c.SameContent && c.Standalone && c.SingleAnswer
}

// Verdict is one judge's reading of one derived question, with the field names
// of Logbook-ML's judgements.jsonl.
type Verdict struct {
	Criteria      Criteria `json:"criterios"`
	CommandAgrees bool     `json:"concordaComComando"`
	KeepsArea     bool     `json:"mantemAArea"`
	CopiedText    bool     `json:"copiaTexto"`
	Correct       []string `json:"corretas"` // the letters the judge found correct
	Quality       int      `json:"qualidade"`
	Passes        bool     `json:"passes"`
	Reason        string   `json:"motivo"`
}

type rawVerdict struct {
	Judgements []struct {
		Letter  string `json:"letra"`
		Correct any    `json:"correta"`
	} `json:"julgamentos"`
	ConsistentKey *bool   `json:"consistente_gabarito"`
	SameContent   *bool   `json:"mesmo_conteudo"`
	Standalone    *bool   `json:"independente"`
	CommandAgrees *bool   `json:"concorda_com_comando"`
	KeepsArea     *bool   `json:"mantem_a_area"`
	Quality       float64 `json:"qualidade"`
	Reason        string  `json:"motivo"`
}

// Parse applies the labelling rules of Logbook-ML (decidir) to a judge's
// reply. key is the letter the generator marked and copied says whether an
// alternative repeats the base text, which is checked in code and not asked.
func Parse(reply, key string, copied bool) (Verdict, error) {
	var raw rawVerdict
	if err := json.Unmarshal([]byte(outerJSON(reply)), &raw); err != nil {
		return Verdict{}, fmt.Errorf("decode judge reply: %w", err)
	}
	correct, err := correctLetters(raw)
	if err != nil {
		return Verdict{}, err
	}
	for _, field := range []*bool{raw.ConsistentKey, raw.SameContent, raw.Standalone, raw.CommandAgrees, raw.KeepsArea} {
		if field == nil {
			return Verdict{}, errors.New("judge reply misses a boolean field")
		}
	}
	if raw.Quality != 1 && raw.Quality != 2 && raw.Quality != 3 {
		return Verdict{}, errors.New("judge quality is not 1 to 3")
	}
	v := Verdict{
		Criteria: Criteria{
			ConsistentKey: *raw.ConsistentKey, SameContent: *raw.SameContent, Standalone: *raw.Standalone,
			SingleAnswer: len(correct) == 1 && correct[0] == key,
		},
		CommandAgrees: *raw.CommandAgrees, KeepsArea: *raw.KeepsArea, CopiedText: copied,
		Correct: correct, Quality: int(raw.Quality), Reason: raw.Reason,
	}
	// As in the human labelling, a failed criterion forces the lowest grade.
	if !v.Criteria.all() {
		v.Quality = 1
	}
	v.Passes = v.Criteria.all() && v.CommandAgrees && v.KeepsArea && !v.CopiedText && v.Quality >= minQuality
	return v, nil
}

type rawBlindVerdict struct {
	Correct       []string `json:"corretas"`
	SameContent   *int     `json:"mesmo_conteudo"`
	Standalone    *int     `json:"independente"`
	CommandAgrees *int     `json:"concorda_comando"`
	KeepsArea     *int     `json:"mantem_area"`
	CopiedText    *int     `json:"copia_texto"`
	Quality       *int     `json:"qualidade"`
}

// ParseBlind applies the labelling rules of Logbook-ML (decidir(..., cego=True))
// to a blind judge's compact JSON reply.
func ParseBlind(reply, key string, copied bool) (Verdict, error) {
	var raw rawBlindVerdict
	if err := json.Unmarshal([]byte(outerJSON(reply)), &raw); err != nil {
		return Verdict{}, fmt.Errorf("decode blind judge reply: %w", err)
	}
	if raw.Correct == nil {
		return Verdict{}, errors.New("blind judge reply misses corretas")
	}
	correct := make([]string, 0, len(raw.Correct))
	for _, letter := range raw.Correct {
		clean := strings.ToUpper(strings.TrimSpace(letter))
		if !slices.Contains(enem.AlternativeLetters, clean) {
			return Verdict{}, fmt.Errorf("invalid letter in corretas: %q", letter)
		}
		if !slices.Contains(correct, clean) {
			correct = append(correct, clean)
		}
	}
	slices.Sort(correct)
	for _, field := range []*int{raw.SameContent, raw.Standalone, raw.CommandAgrees, raw.KeepsArea, raw.CopiedText} {
		if field == nil || (*field != 0 && *field != 1) {
			return Verdict{}, errors.New("blind judge reply misses a 0/1 field")
		}
	}
	if raw.Quality == nil || (*raw.Quality != 1 && *raw.Quality != 2 && *raw.Quality != 3) {
		return Verdict{}, errors.New("judge quality is not 1 to 3")
	}
	cleanKey := strings.ToUpper(strings.TrimSpace(key))
	v := Verdict{
		Criteria: Criteria{
			ConsistentKey: slices.Contains(correct, cleanKey),
			SameContent:   *raw.SameContent == 1,
			Standalone:    *raw.Standalone == 1,
			SingleAnswer:  len(correct) == 1 && correct[0] == cleanKey,
		},
		CommandAgrees: *raw.CommandAgrees == 1,
		KeepsArea:     *raw.KeepsArea == 1,
		CopiedText:    copied || *raw.CopiedText == 1,
		Correct:       correct,
		Quality:       *raw.Quality,
	}
	if !v.Criteria.all() {
		v.Quality = 1
	}
	v.Passes = v.Criteria.all() && v.CommandAgrees && v.KeepsArea && !v.CopiedText && v.Quality >= minQuality
	return v, nil
}

// correctLetters needs one judgement for each of A to E.
func correctLetters(raw rawVerdict) ([]string, error) {
	letters := make([]string, 0, len(raw.Judgements))
	correct := []string{}
	for _, j := range raw.Judgements {
		letters = append(letters, j.Letter)
		if j.Correct == true {
			correct = append(correct, j.Letter)
		}
	}
	slices.Sort(letters)
	slices.Sort(correct)
	if !slices.Equal(letters, enem.AlternativeLetters) {
		return nil, errors.New("judge reply has no judgement for each alternative")
	}
	return correct, nil
}

// outerJSON keeps the outermost object when the model writes text or code
// fences around it.
func outerJSON(reply string) string {
	text := strings.TrimSpace(reply)
	if json.Valid([]byte(text)) {
		return text
	}
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start >= 0 && start < end {
		return text[start : end+1]
	}
	return text
}
