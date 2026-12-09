package judge

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/validity"
)

// The fixture is written by Logbook-ML (src/enem/paridade.py --juiz) and sits
// with the other parity fixtures of the classifier.
const parityFile = "../validity/testdata/juiz-paridade.json"

type parityCase struct {
	Name string `json:"caso"`
	Item struct {
		Question     string   `json:"question"`
		Alternatives []string `json:"alternatives"`
		DerivedKey   string   `json:"derivedKey"`
	} `json:"item"`
	Base     enem.Question `json:"base"`
	Document string        `json:"documento"`
	Reply    any           `json:"respostaDoModelo"`
	Copied   bool          `json:"copiaTexto"`
	Verdict  *Verdict      `json:"veredito"`
	Features []float64     `json:"atributos"`
}

type parityStored struct {
	ItemID   string    `json:"itemId"`
	Key      string    `json:"derivedKey"`
	Verdict  *Verdict  `json:"veredito"`
	Features []float64 `json:"atributos"`
}

type parity struct {
	Instructions string          `json:"instrucoes"`
	Prompt       string          `json:"prompt"`
	Schema       json.RawMessage `json:"esquema"`
	Names        []string        `json:"nomes"`
	Cases        []parityCase    `json:"casos"`
	Stored       []parityStored  `json:"vereditosReais"`
	Blind        *struct {
		Instructions string          `json:"instrucoes"`
		Prompt       string          `json:"prompt"`
		Schema       json.RawMessage `json:"esquema"`
		Cases        []parityCase    `json:"casos"`
		Stored       []parityStored  `json:"vereditosReais"`
	} `json:"cego"`
}

func loadParity(t *testing.T) parity {
	t.Helper()
	data, err := os.ReadFile(parityFile)
	if err != nil {
		t.Fatal(err)
	}
	var p parity
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Cases) == 0 || len(p.Stored) == 0 {
		t.Fatal("empty parity fixture")
	}
	return p
}

func sameFeatures(t *testing.T, name string, names []string, got map[string]float64, want []float64) {
	t.Helper()
	if len(got) != len(names) || len(want) != len(names) {
		t.Fatalf("%s: %d features, want %d", name, len(got), len(names))
	}
	for i, feature := range names {
		if math.Abs(got[feature]-want[i]) > 1e-12 {
			t.Errorf("%s: %s = %v, want %v", name, feature, got[feature], want[i])
		}
	}
}

func TestPromptSchemaAndNamesMatchLogbookML(t *testing.T) {
	p := loadParity(t)
	if instructions != p.Instructions {
		t.Fatal("the embedded instructions differ from Logbook-ML's")
	}
	if PromptVersion() != p.Prompt {
		t.Fatalf("PromptVersion() = %s, want %s", PromptVersion(), p.Prompt)
	}
	// The app sends the strict form: every object closed, as the Python client does.
	var sent, trained any
	if err := json.Unmarshal(Schema(), &sent); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(p.Schema, &trained); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sent, strict(trained)) {
		t.Fatalf("schema = %v\nwant %v", sent, strict(trained))
	}
	// And in the same field order: the model writes its answer in that order.
	if got, want := propertyOrder(t, Schema()), propertyOrder(t, p.Schema); !slices.Equal(got, want) {
		t.Fatalf("field order = %v, want %v", got, want)
	}
	if !slices.Equal(validity.JudgeNames, p.Names) {
		t.Fatalf("names = %v, want %v", validity.JudgeNames, p.Names)
	}
}

// propertyOrder lists every object key of a JSON document in the order written,
// leaving out the additionalProperties the strict form adds.
func propertyOrder(t *testing.T, document []byte) []string {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(document))
	var keys []string
	var walk func()
	walk = func() {
		token, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		switch token {
		case json.Delim('{'):
			for decoder.More() {
				key, err := decoder.Token()
				if err != nil {
					t.Fatal(err)
				}
				if key != "additionalProperties" {
					keys = append(keys, key.(string))
				}
				walk()
			}
			_, _ = decoder.Token()
		case json.Delim('['):
			for decoder.More() {
				walk()
			}
			_, _ = decoder.Token()
		}
	}
	walk()
	return keys
}

func strict(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for key, item := range v {
			out[key] = strict(item)
		}
		if out["type"] == "object" {
			out["additionalProperties"] = false
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = strict(item)
		}
		return out
	default:
		return v
	}
}

func TestDocumentVerdictAndFeaturesMatchLogbookML(t *testing.T) {
	p := loadParity(t)
	for _, c := range p.Cases {
		pair := derived.Pair{Question: c.Item.Question, Alternatives: c.Item.Alternatives, Key: c.Item.DerivedKey}
		if got := Document(c.Base, pair); got != c.Document {
			t.Errorf("%s: document =\n%q\nwant\n%q", c.Name, got, c.Document)
		}
		copied := validity.CopiesBase(c.Base.Stem, pair.Alternatives)
		if copied != c.Copied {
			t.Errorf("%s: copied = %v, want %v", c.Name, copied, c.Copied)
		}
		var verdict *Verdict
		if c.Reply != nil {
			reply, ok := c.Reply.(string)
			if !ok {
				encoded, err := json.Marshal(c.Reply)
				if err != nil {
					t.Fatal(err)
				}
				reply = string(encoded)
			}
			parsed, err := Parse(reply, pair.Key, copied)
			if err != nil {
				t.Fatalf("%s: Parse() = %v", c.Name, err)
			}
			verdict = &parsed
		}
		if !reflect.DeepEqual(verdict, c.Verdict) {
			t.Errorf("%s: verdict = %+v, want %+v", c.Name, verdict, c.Verdict)
		}
		sameFeatures(t, c.Name, p.Names, Features(verdict, pair.Key), c.Features)
	}
}

func TestStoredRealVerdictsGiveTheSameFeatures(t *testing.T) {
	p := loadParity(t)
	for _, c := range p.Stored {
		sameFeatures(t, c.ItemID, p.Names, Features(c.Verdict, c.Key), c.Features)
	}
}

func TestBlindPromptSchemaVerdictsAndGemma4FeaturesMatchLogbookML(t *testing.T) {
	p := loadParity(t)
	if p.Blind == nil || len(p.Blind.Cases) == 0 || len(p.Blind.Stored) == 0 {
		t.Fatal("missing blind parity section in juiz-paridade.json")
	}
	if BlindInstructions() != p.Blind.Instructions {
		t.Fatal("the embedded blind instructions differ from Logbook-ML's")
	}
	if BlindPromptVersion() != p.Blind.Prompt {
		t.Fatalf("BlindPromptVersion() = %s, want %s", BlindPromptVersion(), p.Blind.Prompt)
	}
	var sent, trained any
	if err := json.Unmarshal(BlindSchema(), &sent); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(p.Blind.Schema, &trained); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sent, strict(trained)) {
		t.Fatalf("blind schema = %v\nwant %v", sent, strict(trained))
	}
	if got, want := propertyOrder(t, BlindSchema()), propertyOrder(t, p.Blind.Schema); !slices.Equal(got, want) {
		t.Fatalf("blind field order = %v, want %v", got, want)
	}
	for _, c := range p.Blind.Cases {
		pair := derived.Pair{Question: c.Item.Question, Alternatives: c.Item.Alternatives, Key: c.Item.DerivedKey}
		if got := BlindDocument(c.Base, pair); got != c.Document {
			t.Errorf("%s: blind document =\n%q\nwant\n%q", c.Name, got, c.Document)
		}
		copied := validity.CopiesBase(c.Base.Stem, pair.Alternatives)
		if copied != c.Copied {
			t.Errorf("%s: copied = %v, want %v", c.Name, copied, c.Copied)
		}
		var verdict *Verdict
		if c.Reply != nil {
			reply, ok := c.Reply.(string)
			if !ok {
				encoded, err := json.Marshal(c.Reply)
				if err != nil {
					t.Fatal(err)
				}
				reply = string(encoded)
			}
			parsed, err := ParseBlind(reply, pair.Key, copied)
			if err != nil {
				t.Fatalf("%s: ParseBlind() = %v", c.Name, err)
			}
			verdict = &parsed
		}
		if !reflect.DeepEqual(verdict, c.Verdict) {
			t.Errorf("%s: verdict = %+v, want %+v", c.Name, verdict, c.Verdict)
		}
		sameFeatures(t, c.Name, p.Names, Features(verdict, pair.Key), c.Features)
	}
	for _, c := range p.Blind.Stored {
		sameFeatures(t, c.ItemID, p.Names, Features(c.Verdict, c.Key), c.Features)
	}
	// Check accepts a gemma4:e4b blind classifier with reasoning enabled.
	reasoning := true
	if err := Check(validity.JudgeSpec{
		Name: "gemma4-e4b", Ollama: "gemma4:e4b", Prompt: BlindPromptVersion(),
		Reasoning: &reasoning, Blind: true,
	}); err != nil {
		t.Fatalf("Check(gemma4:e4b blind) = %v", err)
	}
}
