package validity

import (
	"context"
	"errors"
	"testing"

	"logbook/internal/ml/derived"
)

var filterPairs = []derived.Pair{
	{Question: "Qual é a resposta?", Answer: "certa"},
	{Question: "Qual é a resposta?", Answer: "errada"},
	{Question: "E agora?", Answer: "certa"},
}

func keyEmbedder() *vectorEmbedder {
	return &vectorEmbedder{vectors: map[string][]float32{"certa": {1, 0}, "errada": {0, 1}}}
}

func TestFilterRejectsWhatTheClassifierMarksInvalidInPairOrder(t *testing.T) {
	classifier := answerKeyTree()
	verdicts, err := NewFilter(&classifier, keyEmbedder()).Check(context.Background(), filterBase(), filterPairs)
	if err != nil {
		t.Fatal(err)
	}
	want := []Verdict{
		{Decision: DecisionApproved, PInvalid: 0.1, Model: "decision_tree depth=1"},
		{Decision: DecisionRejected, PInvalid: 0.9, Model: "decision_tree depth=1"},
		{Decision: DecisionApproved, PInvalid: 0.1, Model: "decision_tree depth=1"},
	}
	if len(verdicts) != len(want) {
		t.Fatalf("verdicts = %+v", verdicts)
	}
	for i := range want {
		if verdicts[i] != want[i] {
			t.Fatalf("verdict %d = %+v, want %+v", i, verdicts[i], want[i])
		}
	}
}

func TestFilterLeavesPairsUnfilteredWithoutModelOrEmbeddings(t *testing.T) {
	classifier := answerKeyTree()
	cases := map[string]*Filter{
		"no classifier":    NewFilter(nil, keyEmbedder()),
		"empty classifier": NewFilter(&Classifier{}, keyEmbedder()),
		"no embedder":      NewFilter(&classifier, nil),
		"embed fails":      NewFilter(&classifier, &vectorEmbedder{err: errors.New("ollama down")}),
	}
	for name, filter := range cases {
		verdicts, err := filter.Check(context.Background(), filterBase(), filterPairs)
		if err != nil {
			t.Fatalf("%s: err = %v, want nil", name, err)
		}
		if len(verdicts) != len(filterPairs) {
			t.Fatalf("%s: %d verdicts, want %d", name, len(verdicts), len(filterPairs))
		}
		for _, v := range verdicts {
			if v != (Verdict{Decision: DecisionUnfiltered}) {
				t.Fatalf("%s: verdict = %+v, want Unfiltered", name, v)
			}
		}
	}
}

func TestFilterReturnsOnlyContextCancellation(t *testing.T) {
	classifier := answerKeyTree()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for name, filter := range map[string]*Filter{
		"with model":    NewFilter(&classifier, keyEmbedder()),
		"without model": NewFilter(nil, nil),
	} {
		if _, err := filter.Check(ctx, filterBase(), filterPairs); !errors.Is(err, context.Canceled) {
			t.Fatalf("%s: err = %v, want context.Canceled", name, err)
		}
	}
}

// pendingCommandTree rejects a pair whose command was cut mid-sentence
// (cmd_pendente) and reads one embedding feature, so the filter has to build
// both kinds of features.
func pendingCommandTree() Classifier {
	return Classifier{
		Family: "decision_tree", Params: "lexical", Threshold: 0.5,
		FeatureNames: []string{"cos_answer_correct", "cmd_pendente"},
		Tree:         &Tree{Root: &TreeNode{Feature: 1, Threshold: 0.5, Left: &TreeNode{Proba: 0.1}, Right: &TreeNode{Proba: 0.9}}},
	}
}

func TestFilterScoresLexicalFeaturesFromTheAlternatives(t *testing.T) {
	classifier := pendingCommandTree()
	alternatives := []string{"Uma.", "Duas.", "Três.", "Quatro.", "Cinco."}
	pairs := []derived.Pair{
		{Question: "Qual é a resposta?", Alternatives: alternatives, Key: "B", Answer: "Duas."},
		{Question: "Qual foi a consequência da", Alternatives: alternatives, Key: "B", Answer: "Duas."},
	}
	verdicts, err := NewFilter(&classifier, keyEmbedder()).Check(context.Background(), filterBase(), pairs)
	if err != nil {
		t.Fatal(err)
	}
	if verdicts[0].Decision != DecisionApproved || verdicts[1].Decision != DecisionRejected {
		t.Fatalf("verdicts = %+v; the cut command must be rejected and the complete one approved", verdicts)
	}
	if verdicts[1].Model != "decision_tree lexical" {
		t.Fatalf("model = %q", verdicts[1].Model)
	}
}

func TestFilterLeavesAPairUnfilteredWhenALexicalModelCannotReadIt(t *testing.T) {
	classifier := pendingCommandTree()
	pairs := []derived.Pair{
		{Question: "Qual é a resposta?", Answer: "certa"}, // no alternatives, no key
		{Question: "Qual foi a consequência da", Alternatives: []string{"a", "b", "c", "d", "e"}, Key: "A", Answer: "a"},
	}
	verdicts, err := NewFilter(&classifier, keyEmbedder()).Check(context.Background(), filterBase(), pairs)
	if err != nil {
		t.Fatal(err)
	}
	if verdicts[0] != (Verdict{Decision: DecisionUnfiltered}) {
		t.Fatalf("pair without alternatives = %+v, want Unfiltered", verdicts[0])
	}
	if verdicts[1].Decision != DecisionRejected {
		t.Fatalf("readable pair = %+v, want Rejected", verdicts[1])
	}
}

func TestFilterWithAnEmbeddingModelStillScoresPairsWithoutAlternatives(t *testing.T) {
	classifier := answerKeyTree()
	verdicts, err := NewFilter(&classifier, keyEmbedder()).Check(context.Background(), filterBase(), filterPairs)
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range verdicts {
		if v.Decision == DecisionUnfiltered {
			t.Fatalf("pair %d unfiltered: an embedding-only model does not need the alternatives", i)
		}
	}
}
