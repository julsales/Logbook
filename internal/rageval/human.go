package rageval

import (
	"errors"
	"strings"
)

type Source struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}
type Answer struct {
	ID       string   `json:"id"`
	Query    string   `json:"query"`
	Body     string   `json:"body"`
	Sources  []Source `json:"sources"`
	Cited    []string `json:"cited_sources"`
	DataKind string   `json:"data_kind"`
}
type CitationJudgment struct {
	SourceID  string `json:"source_id"`
	Sentence  string `json:"sentence"`
	Supported *bool  `json:"supported"`
}
type Judgment struct {
	RunID     string             `json:"run_id"`
	AnswerID  string             `json:"answer_id"`
	Rater     string             `json:"rater"`
	Faithful  *bool              `json:"faithful"`
	Relevance *int               `json:"relevance"`
	Citations []CitationJudgment `json:"citations"`
}
type HumanReport struct {
	Answers                   int     `json:"answers"`
	Faithfulness              float64 `json:"faithfulness_both_raters"`
	CitationPrecision         float64 `json:"citation_precision"`
	MeanRelevance             float64 `json:"mean_relevance"`
	Citations                 int     `json:"cited_sources"`
	FaithfulnessDisagreements int     `json:"faithfulness_disagreements"`
}

func validateSheet(runID string, answers []Answer, sheet []Judgment) (string, map[string]Judgment, error) {
	if runID == "" || len(sheet) != len(answers) || len(answers) == 0 {
		return "", nil, errors.New("incomplete human judgment sheet")
	}
	byID := map[string]Answer{}
	for _, a := range answers {
		if a.ID == "" || byID[a.ID].ID != "" {
			return "", nil, errors.New("invalid answer identities")
		}
		byID[a.ID] = a
	}
	rater := ""
	judgments := map[string]Judgment{}
	for _, j := range sheet {
		j.Rater = strings.TrimSpace(j.Rater)
		a, ok := byID[j.AnswerID]
		if !ok || judgments[j.AnswerID].AnswerID != "" || j.RunID != runID || strings.TrimSpace(j.Rater) == "" || j.Faithful == nil || j.Relevance == nil || *j.Relevance < 1 || *j.Relevance > 5 {
			return "", nil, errors.New("invalid, stale, or incomplete human judgment")
		}
		if rater == "" {
			rater = j.Rater
		}
		if rater != j.Rater {
			return "", nil, errors.New("sheet mixes raters")
		}
		expected := map[string]bool{}
		for _, id := range a.Cited {
			if id == "" || expected[id] {
				return "", nil, errors.New("invalid cited source identities")
			}
			expected[id] = true
		}
		if len(j.Citations) != len(expected) {
			return "", nil, errors.New("every cited source needs human judgment")
		}
		seen := map[string]bool{}
		for _, c := range j.Citations {
			if !expected[c.SourceID] || seen[c.SourceID] || c.Supported == nil {
				return "", nil, errors.New("incomplete citation judgments")
			}
			sentence := strings.TrimSpace(c.Sentence)
			if sentence != "" && !strings.Contains(a.Body, sentence) {
				return "", nil, errors.New("citation sentence is absent from the answer")
			}
			if *c.Supported && sentence == "" {
				return "", nil, errors.New("supported citation requires its verbatim answer sentence")
			}
			seen[c.SourceID] = true
		}
		judgments[j.AnswerID] = j
	}
	return rater, judgments, nil
}

func ScoreHuman(runID string, answers []Answer, a, b []Judgment) (HumanReport, error) {
	raterA, first, err := validateSheet(runID, answers, a)
	if err != nil {
		return HumanReport{}, err
	}
	raterB, second, err := validateSheet(runID, answers, b)
	if err != nil {
		return HumanReport{}, err
	}
	if raterA == raterB {
		return HumanReport{}, errors.New("two distinct human raters are required")
	}
	report := HumanReport{Answers: len(answers)}
	supported := 0
	for _, answer := range answers {
		x, y := first[answer.ID], second[answer.ID]
		if *x.Faithful && *y.Faithful {
			report.Faithfulness++
		}
		if *x.Faithful != *y.Faithful {
			report.FaithfulnessDisagreements++
		}
		report.MeanRelevance += float64(*x.Relevance + *y.Relevance)
		report.Citations += len(answer.Cited)
		for _, sheet := range []Judgment{x, y} {
			for _, citation := range sheet.Citations {
				if *citation.Supported {
					supported++
				}
			}
		}
	}
	report.Faithfulness /= float64(report.Answers)
	report.MeanRelevance /= float64(2 * report.Answers)
	if report.Citations > 0 {
		report.CitationPrecision = float64(supported) / float64(2*report.Citations)
	}
	return report, nil
}

func JudgmentTemplate(runID, rater string, answers []Answer) []Judgment {
	out := make([]Judgment, 0, len(answers))
	for _, answer := range answers {
		j := Judgment{RunID: runID, AnswerID: answer.ID, Rater: rater, Citations: []CitationJudgment{}}
		for _, source := range answer.Cited {
			j.Citations = append(j.Citations, CitationJudgment{SourceID: source})
		}
		out = append(out, j)
	}
	return out
}
