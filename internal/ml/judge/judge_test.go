package judge

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

// golden is written from Logbook-ML's own code (src/enem/juiz.py): the request
// it sends and what its decidir returns for each reply.
type golden struct {
	Base enem.Question
	Item struct {
		Question     string
		DerivedKey   string
		Alternatives []string
	}
	System   string
	User     string
	Verdicts []struct {
		Name   string
		Reply  string
		Key    string
		Copied bool
		Want   *Verdict
	}
}

func loadGolden(t *testing.T) golden {
	t.Helper()
	data, err := os.ReadFile("testdata/juiz-golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(data, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestRequestIsTheOneLogbookMLSends(t *testing.T) {
	g := loadGolden(t)
	pair := derived.Pair{Question: g.Item.Question, Key: g.Item.DerivedKey, Alternatives: g.Item.Alternatives}
	if got := SystemPrompt(); got != g.System {
		t.Fatalf("system prompt = %q, want %q", got, g.System)
	}
	if got := UserMessage(Document(g.Base, pair)); got != g.User {
		t.Fatalf("user message differs:\n got %q\nwant %q", got, g.User)
	}
	schema := Schema()
	if schema["additionalProperties"] != false || len(schema["required"].([]any)) != 8 {
		t.Fatalf("schema = %v", schema)
	}
}

func TestDocumentGivesAlternativesTheTrainingStyle(t *testing.T) {
	g := loadGolden(t)
	pair := derived.Pair{Question: g.Item.Question, Key: g.Item.DerivedKey, Alternatives: []string{"oxigênio", "nitrogênio;", "B) hidrogênio", "metano", "gás carbônico"}}
	if got := UserMessage(Document(g.Base, pair)); got != g.User {
		t.Fatalf("user message differs:\n got %q\nwant %q", got, g.User)
	}
}

func TestParseDecidesLikeLogbookML(t *testing.T) {
	for _, c := range loadGolden(t).Verdicts {
		got, err := Parse(c.Reply, c.Key, c.Copied)
		if c.Want == nil {
			if err == nil {
				t.Errorf("%s: Parse() = %+v, want an error", c.Name, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: Parse() error = %v", c.Name, err)
			continue
		}
		if !reflect.DeepEqual(got, *c.Want) {
			t.Errorf("%s: Parse() = %+v, want %+v", c.Name, got, *c.Want)
		}
	}
}
