package validity

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestFeaturesUseEmbeddingSimilarities(t *testing.T) {
	f := Features(Texts{
		Question: []float32{1, 0}, Stem: []float32{1, 0},
		Answer: []float32{0, 1}, Correct: []float32{0, 1}, Wrong: [][]float32{{1, 0}},
		Pair: []float32{1, 1}, BasePair: []float32{1, 1},
		QuestionText: "Qual é a organela?", AnswerText: "Mitocôndria",
	})
	if len(f) != len(FeatureNames) {
		t.Fatalf("len = %d, want %d", len(f), len(FeatureNames))
	}
	if f[0] != 1 || f[1] != 1 || f[2] != 0 || f[3] != 1 || f[5] != 0 {
		t.Fatalf("features = %v", f)
	}
	if math.Abs(f[6]-math.Log1p(4)) > 1e-12 || math.Abs(f[7]-math.Log1p(1)) > 1e-12 {
		t.Fatalf("length features = %v %v", f[6], f[7])
	}
}

// answerKeyTree marks a pair invalid when its answer is far from the key (cos_answer_correct ≤ 0.5).
func answerKeyTree() Classifier {
	return Classifier{
		Family: "decision_tree", Params: "depth=1", Threshold: 0.5, FeatureNames: FeatureNames,
		Tree: &Tree{Root: &TreeNode{Feature: 1, Threshold: 0.5, Left: &TreeNode{Proba: 0.9}, Right: &TreeNode{Proba: 0.1}}},
	}
}

func TestLoadClassifierRefusesADifferentFeatureList(t *testing.T) {
	c := answerKeyTree()
	c.FeatureNames = append([]string{"renamed"}, FeatureNames[1:]...)
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadClassifier(data); err == nil {
		t.Fatal("LoadClassifier(renamed feature) error = nil")
	}
}

func TestLoadClassifierRefusesModelsThatCannotScoreTheFeatureVector(t *testing.T) {
	d := len(FeatureNames)
	scaler := Scaler{Mean: make([]float64, d), Scale: make([]float64, d)}
	for i := range scaler.Scale {
		scaler.Scale[i] = 1
	}
	row := make([]float64, d)
	leaf := func() *TreeNode { return &TreeNode{Proba: 0.5} }
	cases := map[string]Classifier{
		"logistic with too few weights":     {Logistic: &Logistic{Scaler: scaler, Weights: make([]float64, d-1)}},
		"logistic with a short scaler":      {Logistic: &Logistic{Scaler: Scaler{Mean: []float64{0}, Scale: []float64{1}}, Weights: make([]float64, d)}},
		"logistic with a zero scale":        {Logistic: &Logistic{Scaler: Scaler{Mean: make([]float64, d), Scale: make([]float64, d)}, Weights: make([]float64, d)}},
		"knn without k":                     {KNN: &KNN{Scaler: scaler, Points: [][]float64{row}, Labels: []bool{true}}},
		"knn without points":                {KNN: &KNN{K: 3, Scaler: scaler}},
		"knn with mismatched labels":        {KNN: &KNN{K: 1, Scaler: scaler, Points: [][]float64{row}, Labels: nil}},
		"knn with a short point":            {KNN: &KNN{K: 1, Scaler: scaler, Points: [][]float64{{0}}, Labels: []bool{true}}},
		"tree without a root":               {Tree: &Tree{}},
		"tree split on a missing feature":   {Tree: &Tree{Root: &TreeNode{Feature: d, Left: leaf(), Right: leaf()}}},
		"tree split with one child":         {Tree: &Tree{Root: &TreeNode{Feature: 0, Left: leaf()}}},
		"forest without trees":              {Forest: &Forest{}},
		"forest with an empty tree":         {Forest: &Forest{Trees: []*TreeNode{nil}}},
		"forest split on a missing feature": {Forest: &Forest{Trees: []*TreeNode{{Feature: d, Left: leaf(), Right: leaf()}}}},
	}
	for name, classifier := range cases {
		classifier.Family, classifier.FeatureNames = "x", FeatureNames
		data, err := json.Marshal(classifier)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := LoadClassifier(data); err == nil {
			t.Errorf("LoadClassifier(%s) error = nil", name)
		}
	}
}

func TestForestAveragesItsTrees(t *testing.T) {
	stump := func(low, high float64) *TreeNode {
		return &TreeNode{Feature: 1, Threshold: 0.5, Left: &TreeNode{Proba: low}, Right: &TreeNode{Proba: high}}
	}
	c := Classifier{Family: "random_forest", Threshold: 0.5, FeatureNames: FeatureNames,
		Forest: &Forest{Trees: []*TreeNode{stump(1, 0), stump(0.5, 0), stump(0.9, 0.3)}}}
	row := make([]float64, len(FeatureNames))
	if got := c.Proba(row); math.Abs(got-0.8) > 1e-12 {
		t.Fatalf("P(invalid) left = %v, want 0.8", got)
	}
	row[1] = 1
	if invalid, p := c.Invalid(row); invalid || math.Abs(p-0.1) > 1e-12 {
		t.Fatalf("Invalid(right) = %v, %v; want false, 0.1", invalid, p)
	}
}

// TestClassifiersScoreLikeTheirLibrary loads classifiers exported by the
// training in Logbook-ML (src/enem/paridade.py) and checks that the app gives
// the same P(invalid) that scikit-learn, LightGBM and XGBoost gave for the same rows.
func TestClassifiersScoreLikeTheirLibrary(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "sklearn-paridade.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Rows   [][]float64 `json:"rows"`
		Models []struct {
			Classifier json.RawMessage `json:"classifier"`
			Proba      []float64       `json:"proba"`
			Tolerance  float64         `json:"tolerance"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	families := map[string]bool{}
	for _, m := range fixture.Models {
		c, err := LoadClassifier(m.Classifier)
		if err != nil {
			t.Fatal(err)
		}
		families[c.Family] = true
		for i, row := range fixture.Rows {
			if got := c.Proba(row); math.Abs(got-m.Proba[i]) > m.Tolerance {
				t.Fatalf("%s row %d: P(invalid) = %v, library %v (tolerance %g)", c.ID(), i, got, m.Proba[i], m.Tolerance)
			}
		}
	}
	for _, family := range []string{"logistic_regression", "knn", "decision_tree", "random_forest", "lightgbm", "xgboost"} {
		if !families[family] {
			t.Errorf("fixture has no %s model", family)
		}
	}
}
