package validity

import (
	"context"
	"strings"
	"testing"
)

// judgeNames registers placeholder judge features for one test. The real
// names come from Logbook-ML and are listed in JudgeNames.
func judgeNames(t *testing.T, names ...string) {
	t.Helper()
	previous := JudgeNames
	JudgeNames = names
	t.Cleanup(func() { JudgeNames = previous })
}

// judgeTree rejects a pair when its judge feature is at or below 0.5.
func judgeTree(name string) Classifier {
	return Classifier{
		Family: "decision_tree", Params: "judge", Threshold: 0.5, FeatureNames: []string{"cos_answer_correct", name},
		Tree: &Tree{Root: &TreeNode{Feature: 1, Threshold: 0.5, Left: &TreeNode{Proba: 0.9}, Right: &TreeNode{Proba: 0.1}}},
	}
}

func TestClassifierAcceptsRegisteredJudgeFeaturesByName(t *testing.T) {
	classifier := judgeTree("juiz_test_ok")
	if err := classifier.checkFeatures(); err == nil || !strings.Contains(err.Error(), "newer app") {
		t.Fatalf("checkFeatures() before registering = %v, want the newer-app refusal", err)
	}
	judgeNames(t, "juiz_test_ok")
	if err := classifier.checkFeatures(); err != nil {
		t.Fatalf("checkFeatures() = %v", err)
	}
	if !classifier.NeedsJudge() || classifier.NeedsLexical() {
		t.Fatalf("NeedsJudge() = %v, NeedsLexical() = %v", classifier.NeedsJudge(), classifier.NeedsLexical())
	}
	embeddingOnly := answerKeyTree()
	if embeddingOnly.NeedsJudge() {
		t.Fatal("an embedding-only model asks for a judge")
	}
}

func TestFilterScoresJudgeFeaturesByNameAndSkipsUnjudgedPairs(t *testing.T) {
	judgeNames(t, "juiz_test_ok")
	classifier := judgeTree("juiz_test_ok")
	judged := []map[string]float64{
		{"juiz_test_ok": 1, "juiz_not_read": 7},
		{"juiz_test_ok": 0},
		nil, // the judge gave nothing for this pair
	}
	verdicts, err := NewFilter(&classifier, keyEmbedder()).Check(context.Background(), filterBase(), filterPairs, judged...)
	if err != nil {
		t.Fatal(err)
	}
	want := []Decision{DecisionApproved, DecisionRejected, DecisionUnfiltered}
	for i := range want {
		if verdicts[i].Decision != want[i] {
			t.Fatalf("verdict %d = %+v, want %s", i, verdicts[i], want[i])
		}
	}
	// A judge model checks nothing when no judge ran at all.
	verdicts, err = NewFilter(&classifier, keyEmbedder()).Check(context.Background(), filterBase(), filterPairs)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range verdicts {
		if v.Decision != DecisionUnfiltered {
			t.Fatalf("verdict without judges = %+v, want unfiltered", v)
		}
	}
}
