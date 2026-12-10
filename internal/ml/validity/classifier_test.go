package validity

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
)

func allNames() []string { return slices.Concat(FeatureNames, LexicalNames) }

func boostedClassifier(names []string) Classifier {
	stump := func(feature int, threshold, low, high float64, strict bool) *BoostNode {
		return &BoostNode{Feature: feature, Threshold: threshold, Strict: strict,
			Left: &BoostNode{Value: low}, Right: &BoostNode{Value: high}}
	}
	return Classifier{Family: "xgboost", Params: "test", Threshold: 0.5, FeatureNames: names,
		Boosting: &Boosting{Bias: -0.5, Trees: []*BoostNode{stump(0, 0.5, -1, 1, false), stump(1, 0.25, 0.5, 2, true)}}}
}

func TestBoostingAddsLeavesToTheBiasAndSquashes(t *testing.T) {
	c := boostedClassifier(FeatureNames)
	row := make([]float64, len(FeatureNames))
	row[0], row[1] = 0.5, 0.25
	// feature 0 <= 0.5 goes left (-1); feature 1 < 0.25 is false, so right (2): -0.5 - 1 + 2 = 0.5.
	if got, want := c.Proba(row), 1/(1+math.Exp(-0.5)); math.Abs(got-want) > 1e-12 {
		t.Fatalf("P(invalid) = %v, want %v", got, want)
	}
	row[0], row[1] = 0.6, 0.1 // right (1) and left (0.5): -0.5 + 1 + 0.5 = 1
	if got, want := c.Proba(row), 1/(1+math.Exp(-1)); math.Abs(got-want) > 1e-12 {
		t.Fatalf("P(invalid) = %v, want %v", got, want)
	}
}

func TestBoostingStrictSplitsCompareInFloat32(t *testing.T) {
	// 0.1 as float64 is below the float32 threshold 0.1f, but as float32 they are equal: not strictly less.
	c := boostedClassifier(FeatureNames)
	c.Boosting.Trees = []*BoostNode{{Feature: 0, Threshold: float64(float32(0.1)), Strict: true,
		Left: &BoostNode{Value: 3}, Right: &BoostNode{Value: -3}}}
	c.Boosting.Bias = 0
	row := make([]float64, len(FeatureNames))
	row[0] = 0.1
	if got := c.Proba(row); got > 0.05 {
		t.Fatalf("P(invalid) = %v; a value equal to the float32 threshold must go right", got)
	}
}

func TestLoadClassifierAcceptsTheEmbeddingAndLexicalFeatureLists(t *testing.T) {
	for name, names := range map[string][]string{
		"embedding only":      FeatureNames,
		"embedding + lexical": allNames(),
		"a subset":            slices.Concat(FeatureNames[:3], LexicalNames[:2]),
	} {
		data, err := json.Marshal(boostedClassifier(names))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := LoadClassifier(data); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLoadClassifierRefusesFeaturesThisBuildDoesNotKnow(t *testing.T) {
	for name, names := range map[string][]string{
		"unknown name":   append(slices.Clone(FeatureNames), "cmd_from_a_newer_app"),
		"repeated name":  append(slices.Clone(FeatureNames), FeatureNames[0]),
		"empty list":     nil,
		"only a typo":    {"cos_question_stem ", "cos_answer_correct"},
		"renamed lexial": append(slices.Clone(FeatureNames), "cmd_log_palavra"),
	} {
		data, err := json.Marshal(boostedClassifier(names))
		if err != nil {
			t.Fatal(err)
		}
		_, err = LoadClassifier(data)
		if err == nil {
			t.Errorf("%s: LoadClassifier error = nil", name)
		} else if name == "unknown name" && !strings.Contains(err.Error(), "newer") {
			t.Errorf("%s: error %q should tell the model needs a newer app", name, err)
		}
	}
}

func TestLoadClassifierChecksBoostingTrees(t *testing.T) {
	d := len(FeatureNames)
	leaf := func() *BoostNode { return &BoostNode{Value: 1} }
	cases := map[string]*Boosting{
		"no trees":         {},
		"a nil tree":       {Trees: []*BoostNode{nil}},
		"one child":        {Trees: []*BoostNode{{Feature: 0, Left: leaf()}}},
		"missing feature":  {Trees: []*BoostNode{{Feature: d, Left: leaf(), Right: leaf()}}},
		"negative feature": {Trees: []*BoostNode{{Feature: -1, Left: leaf(), Right: leaf()}}},
	}
	for name, b := range cases {
		c := Classifier{Family: "lightgbm", FeatureNames: FeatureNames, Boosting: b}
		data, _ := json.Marshal(c)
		if _, err := LoadClassifier(data); err == nil {
			t.Errorf("%s: LoadClassifier error = nil", name)
		}
	}
}

func TestClassifierPicksItsFeaturesByName(t *testing.T) {
	names := []string{LexicalNames[1], FeatureNames[2]}
	c := boostedClassifier(names)
	full := make([]float64, len(allNames()))
	for i := range full {
		full[i] = float64(i)
	}
	got := c.vector(full, nil)
	if want := []float64{float64(len(FeatureNames) + 1), 2}; !slices.Equal(got, want) {
		t.Fatalf("vector = %v, want %v", got, want)
	}
	if c.NeedsLexical() != true || boostedClassifier(FeatureNames).NeedsLexical() {
		t.Fatalf("NeedsLexical = %v / %v", c.NeedsLexical(), boostedClassifier(FeatureNames).NeedsLexical())
	}
}
