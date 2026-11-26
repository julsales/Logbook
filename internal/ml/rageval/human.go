package rageval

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
	Evidence  string `json:"source_excerpt"`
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
