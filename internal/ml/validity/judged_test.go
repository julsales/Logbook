package validity

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// judgeTree rejects a pair when the named feature is at or below 0.5.
func judgeTree(name string) Classifier {
	return Classifier{
		Family: "decision_tree", Params: "judge", Threshold: 0.5, FeatureNames: []string{"cos_answer_correct", name},
		Judge: &JudgeSpec{Name: "llama-3.1-8b", Ollama: "llama3.1:8b", Prompt: "80bc54e98576"},
		Tree:  &Tree{Root: &TreeNode{Feature: 1, Threshold: 0.5, Left: &TreeNode{Proba: 0.9}, Right: &TreeNode{Proba: 0.1}}},
	}
}

func load(t *testing.T, c Classifier) (Classifier, error) {
	t.Helper()
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return LoadClassifier(data)
}

func TestClassifierReadsJudgeFeaturesByNameAndItsJudgeBlock(t *testing.T) {
	loaded, err := load(t, judgeTree("juiz_chave_correta"))
	if err != nil {
		t.Fatalf("LoadClassifier() = %v", err)
	}
	if !loaded.NeedsJudge() || loaded.NeedsLexical() || loaded.Judge.Ollama != "llama3.1:8b" {
		t.Fatalf("classifier = %+v", loaded)
	}
	embeddingOnly := answerKeyTree()
	if embeddingOnly.NeedsJudge() {
		t.Fatal("an embedding-only model asks for a judge")
	}
	// A panel model (study only) names the judge in every feature.
	if _, err := load(t, judgeTree("juiz_qwen3_14b_chave_correta")); err == nil || !strings.Contains(err.Error(), "newer app") {
		t.Fatalf("panel feature error = %v, want the newer-app refusal", err)
	}
	unnamed := judgeTree("juiz_chave_correta")
	unnamed.Judge = nil
	if _, err := load(t, unnamed); err == nil || !strings.Contains(err.Error(), "juiz") {
		t.Fatalf("missing judge block error = %v", err)
	}
}

func TestFilterScoresJudgeFeaturesByNameAndSkipsUnjudgedPairs(t *testing.T) {
	classifier := judgeTree("juiz_chave_correta")
	judged := []map[string]float64{
		{"juiz_chave_correta": 1, "juiz_qualidade": 7},
		{"juiz_chave_correta": 0},
		nil, // a pair no judge can read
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

func TestClassifierIgnoresTheFieldsThatOnlyDescribeTraining(t *testing.T) {
	data, err := json.Marshal(judgeTree("juiz_chave_correta"))
	if err != nil {
		t.Fatal(err)
	}
	var model map[string]any
	if err := json.Unmarshal(data, &model); err != nil {
		t.Fatal(err)
	}
	model["thresholdRule"] = "aceite-alvo"
	model["acceptRateTarget"] = 0.5
	model["dev"] = map[string]any{"acceptRate": 0.5, "invalidServedRate": 0.2}
	model["juiz"].(map[string]any)["extra"] = "x"
	data, err = json.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadClassifier(data)
	if err != nil || loaded.Threshold != 0.5 || loaded.Judge.Ollama != "llama3.1:8b" {
		t.Fatalf("LoadClassifier() = %+v, %v", loaded, err)
	}
}
