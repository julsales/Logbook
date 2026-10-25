package rageval

import "testing"

func TestHumanScoringRequiresTwoCompleteIndependentSheets(t *testing.T) {
	yes, no := true, false
	four, five := 4, 5
	answers := []Answer{{ID: "a", Body: "ATP stores energy.", Cited: []string{"s"}}}
	a := []Judgment{{RunID: "run", AnswerID: "a", Rater: "rater-a", Faithful: &yes, Relevance: &five, Citations: []CitationJudgment{{SourceID: "s", Sentence: "ATP stores energy.", Supported: &yes}}}}
	b := []Judgment{{RunID: "run", AnswerID: "a", Rater: "rater-b", Faithful: &no, Relevance: &four, Citations: []CitationJudgment{{SourceID: "s", Sentence: "ATP stores energy.", Supported: &no}}}}
	score, err := ScoreHuman("run", answers, a, b)
	if err != nil || score.Faithfulness != 0 || score.CitationPrecision != .5 || score.MeanRelevance != 4.5 {
		t.Fatalf("score=%+v,%v", score, err)
	}
	b[0].Rater = "rater-a"
	if _, err := ScoreHuman("run", answers, a, b); err == nil {
		t.Fatal("same person accepted twice")
	}
	b[0].Rater = "rater-b"
	b[0].Faithful = nil
	if _, err := ScoreHuman("run", answers, a, b); err == nil {
		t.Fatal("incomplete sheet scored")
	}
	b[0].Faithful = &yes
	b[0].RunID = "another-run"
	if _, err := ScoreHuman("run", answers, a, b); err == nil {
		t.Fatal("stale annotations scored")
	}
}
