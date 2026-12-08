package judge

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"logbook/internal/ml/validity"
)

// testdata/juiz-features.json is written with Logbook-ML's atributos(): the
// vector pinned in src/pipeline/test_run.py, stored llama-3.1-8b verdicts of
// lote-py and a judge failure.
func TestFeaturesMatchLogbookML(t *testing.T) {
	data, err := os.ReadFile("testdata/juiz-features.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Names []string
		Cases []struct {
			Name    string
			Verdict *Verdict
			Key     string
			Want    []float64
		}
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(fixture.Names, validity.JudgeNames) {
		t.Fatalf("names = %v, want %v", validity.JudgeNames, fixture.Names)
	}
	for _, c := range fixture.Cases {
		got := Features(c.Verdict, c.Key)
		for i, name := range fixture.Names {
			if math.Abs(got[name]-c.Want[i]) > 1e-12 {
				t.Errorf("%s: %s = %v, want %v", c.Name, name, got[name], c.Want[i])
			}
		}
	}
}

func TestCheckRefusesAnotherPromptOrAJudgeTheAppCannotDownload(t *testing.T) {
	if PromptVersion() != "80bc54e98576" {
		t.Fatalf("PromptVersion() = %s, the embedded instructions differ from Logbook-ML's", PromptVersion())
	}
	spec := validity.JudgeSpec{Name: "llama-3.1-8b", Ollama: "llama3.1:8b", Prompt: "80bc54e98576"}
	if err := Check(spec); err != nil {
		t.Fatalf("Check() = %v", err)
	}
	other := spec
	other.Prompt = "000000000000"
	if err := Check(other); err == nil {
		t.Fatal("another prompt version accepted")
	}
	other = spec
	other.Ollama = "ministral-3:8b"
	if err := Check(other); err == nil {
		t.Fatal("a judge outside the catalog accepted")
	}
}
