package validity

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

// TestLexicalFeaturesMatchPython checks the Go port against the numbers
// Logbook-ML computes (src/enem/paridade.py, atributos_lexicais.atributos_do_app)
// for real silver items and hand-written edge cases.
func TestLexicalFeaturesMatchPython(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "lexical-paridade.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Names []string `json:"names"`
		Bases map[string]struct {
			Stem         string   `json:"stem"`
			Alternatives []string `json:"alternatives"`
			AnswerKey    string   `json:"answerKey"`
			Area         string   `json:"area"`
		} `json:"bases"`
		Cases []struct {
			ID           string    `json:"id"`
			BaseID       string    `json:"baseId"`
			Question     string    `json:"question"`
			Alternatives []string  `json:"alternatives"`
			Key          string    `json:"key"`
			Features     []float64 `json:"features"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(fixture.Names, LexicalNames) {
		t.Fatalf("lexical names differ from Logbook-ML:\n go     %v\n python %v", LexicalNames, fixture.Names)
	}
	if len(fixture.Cases) < 40 {
		t.Fatalf("fixture has %d cases, want the silver items and the edge cases", len(fixture.Cases))
	}
	for _, c := range fixture.Cases {
		b := fixture.Bases[c.BaseID]
		base := enem.Question{ID: c.BaseID, Stem: b.Stem, Alternatives: b.Alternatives, AnswerKey: b.AnswerKey, Area: enem.Area(b.Area)}
		answer := ""
		if i := strings.Index("ABCDE", c.Key); i >= 0 && i < len(c.Alternatives) {
			answer = c.Alternatives[i]
		}
		got, err := LexicalFeatures(base, derived.Pair{Question: c.Question, Alternatives: c.Alternatives, Key: c.Key, Answer: answer})
		if err != nil {
			t.Fatalf("%s: %v", c.ID, err)
		}
		if len(got) != len(c.Features) {
			t.Fatalf("%s: %d features, want %d", c.ID, len(got), len(c.Features))
		}
		for i := range got {
			if math.Abs(got[i]-c.Features[i]) > 1e-9 {
				t.Errorf("%s: %s = %v, python %v", c.ID, LexicalNames[i], got[i], c.Features[i])
			}
		}
	}
}

func lexicalBase() enem.Question {
	return enem.Question{ID: "b", Area: enem.AreaHumanas, AnswerKey: "A",
		Stem:         "A industrialização transformou as cidades europeias no século XIX.\nO texto sugere que:",
		Alternatives: []string{"uma mudança", "uma permanência", "um acaso", "um mito", "uma lenda"}}
}

func lexicalPair() derived.Pair {
	alts := []string{"Uma queda do trabalho.", "Mudanças nas cidades europeias.", "Um acaso.", "Um mito.", "Uma lenda."}
	return derived.Pair{Question: "O texto indica que a industrialização trouxe:", Alternatives: alts, Key: "B", Answer: alts[1]}
}

func lexicalValue(t *testing.T, features []float64, name string) float64 {
	t.Helper()
	i := slices.Index(LexicalNames, name)
	if i < 0 {
		t.Fatalf("no lexical feature %q", name)
	}
	return features[i]
}

func TestLexicalFeaturesReadTheCommandAndTheAlternatives(t *testing.T) {
	pair := lexicalPair()
	pair.Question = "Qual foi a consequência da"
	f, err := LexicalFeatures(lexicalBase(), pair)
	if err != nil {
		t.Fatal(err)
	}
	if lexicalValue(t, f, "cmd_pendente") != 1 {
		t.Error("a command cut on a function word must be flagged")
	}
	pair.Question = "Todas as opções são verdadeiras, EXCETO:"
	f, _ = LexicalFeatures(lexicalBase(), pair)
	if lexicalValue(t, f, "cmd_tem_negacao") != 1 || lexicalValue(t, f, "cmd_termina_dois_pontos") != 1 {
		t.Error("negation and the trailing colon must be flagged")
	}
	if len(f) != len(LexicalNames) {
		t.Fatalf("%d features, want %d", len(f), len(LexicalNames))
	}
}

func TestLexicalFeaturesStyleTheAlternativesLikeTheTrainingData(t *testing.T) {
	styled := lexicalPair()
	raw := styled
	raw.Alternatives = []string{"b) uma queda do trabalho", "Mudanças nas cidades europeias;", "um acaso.", "um mito", "uma lenda"}
	want, err := LexicalFeatures(lexicalBase(), styled)
	if err != nil {
		t.Fatal(err)
	}
	got, err := LexicalFeatures(lexicalBase(), raw)
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Errorf("%s = %v for raw alternatives, %v for styled ones", LexicalNames[i], got[i], want[i])
		}
	}
}

func TestLexicalFeaturesNeedFiveAlternativesAndAValidKey(t *testing.T) {
	for name, edit := range map[string]func(*derived.Pair){
		"no alternatives": func(p *derived.Pair) { p.Alternatives = nil },
		"four options":    func(p *derived.Pair) { p.Alternatives = p.Alternatives[:4] },
		"no key":          func(p *derived.Pair) { p.Key = "" },
		"key outside A-E": func(p *derived.Pair) { p.Key = "F" },
	} {
		pair := lexicalPair()
		edit(&pair)
		if _, err := LexicalFeatures(lexicalBase(), pair); err == nil {
			t.Errorf("%s: error = nil", name)
		}
	}
}

func TestLexicalFeaturesToleratesABaseWithoutAKey(t *testing.T) {
	base := lexicalBase()
	base.AnswerKey = ""
	if _, err := LexicalFeatures(base, lexicalPair()); err != nil {
		t.Fatalf("a base question without a key only loses one feature: %v", err)
	}
}
