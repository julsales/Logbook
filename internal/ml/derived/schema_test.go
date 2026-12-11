package derived

import (
	"context"
	"encoding/json"
	"testing"

	"logbook/internal/ml/enem"
)

type schemaCompleter struct {
	plainCalls int
	schema     json.RawMessage
	reply      string
}

func (s *schemaCompleter) Complete(context.Context, string, string, string) (string, error) {
	s.plainCalls++
	return s.reply, nil
}

func (s *schemaCompleter) CompleteSchema(_ context.Context, _, _, _ string, schema json.RawMessage) (string, error) {
	s.schema = schema
	return s.reply, nil
}

var schemaBase = enem.Question{ID: "2023-100", Year: 2023, Number: 100, Area: enem.AreaNatureza, Stem: "Qual processo libera O2?", Alternatives: []string{"Fotossíntese", "Respiração", "Fermentação", "Digestão", "Osmose"}, AnswerKey: "A"}

const schemaReply = `[{"pergunta":"Qual processo produz O2 nas plantas?","alternativas":["Fotossíntese","Respiração","Fermentação","Transpiração","Osmose"],"correta":"A"},{"pergunta":"Onde ocorre a fotossíntese?","alternativas":["Mitocôndria","Núcleo","Cloroplasto","Ribossomo","Vacúolo"],"correta":"C"},{"pergunta":"Qual gás a fotossíntese consome?","alternativas":["O2","N2","H2","CH4","CO2"],"correta":"E"}]`

func TestTheGeneratorAsksForTheReplySchema(t *testing.T) {
	completer := &schemaCompleter{reply: schemaReply}
	generation, err := Generator{Completer: completer}.Generate(context.Background(), schemaBase, "app", "gemma3:4b")
	if err != nil {
		t.Fatal(err)
	}
	if completer.plainCalls != 0 || len(completer.schema) == 0 {
		t.Fatalf("plain calls = %d, schema = %s; want the constrained call", completer.plainCalls, completer.schema)
	}
	if !generation.FormatValid {
		t.Fatalf("generation = %+v, want a valid reply", generation)
	}
}

func TestTheReplySchemaAsksForThreeQuestionsWithFiveAlternativesAndAKey(t *testing.T) {
	var schema struct {
		Type     string `json:"type"`
		MinItems int    `json:"minItems"`
		MaxItems int    `json:"maxItems"`
		Items    struct {
			Required   []string `json:"required"`
			Properties struct {
				Alternativas struct {
					Type     string `json:"type"`
					MinItems int    `json:"minItems"`
					MaxItems int    `json:"maxItems"`
				} `json:"alternativas"`
				Correta struct {
					Enum []string `json:"enum"`
				} `json:"correta"`
			} `json:"properties"`
		} `json:"items"`
	}
	if err := json.Unmarshal(ReplySchema(), &schema); err != nil {
		t.Fatal(err)
	}
	alternatives := schema.Items.Properties.Alternativas
	if schema.Type != "array" || schema.MinItems != PerBase || schema.MaxItems != PerBase ||
		alternatives.Type != "array" || alternatives.MinItems != 5 || alternatives.MaxItems != 5 ||
		len(schema.Items.Properties.Correta.Enum) != 5 || len(schema.Items.Required) != 3 {
		t.Fatalf("schema = %+v", schema)
	}
}
