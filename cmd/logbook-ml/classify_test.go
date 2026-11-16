package main

import (
	"context"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/labeling"
	"logbook/internal/ml/validity"
)

type lengthEmbedder struct{ calls int }

func (e *lengthEmbedder) Embed(_ context.Context, _ string, texts []string) ([][]float32, error) {
	e.calls++
	out := make([][]float32, len(texts))
	for i, text := range texts {
		out[i] = []float32{float32(len(text)), 1}
	}
	return out, nil
}

func TestBuildExamplesEmbedsEachBaseOnceAndInvertsLabel(t *testing.T) {
	base := enem.Question{ID: "b1", Stem: "Enunciado", Alternatives: []string{"x", "certa", "y", "z", "w"}, AnswerKey: "B"}
	labelled := []labeling.Labelled{
		{Item: labeling.Item{ItemID: "i1", BaseID: "b1", Split: "dev", Question: "Q?", Answer: "certa"}, Valid: true},
		{Item: labeling.Item{ItemID: "i2", BaseID: "b1", Split: "test", Question: "Q?", Answer: "x"}, Valid: false},
	}
	client := &lengthEmbedder{}
	examples, err := buildExamples(context.Background(), client, labelled, []derived.BaseQuestion{{Question: base}})
	if err != nil {
		t.Fatal(err)
	}
	if len(examples) != 2 || examples[0].Invalid || !examples[1].Invalid || len(examples[0].Features) != len(validity.FeatureNames) {
		t.Fatalf("examples = %+v", examples)
	}
	if client.calls != 1 {
		t.Fatalf("embed calls = %d, want 1 (both items share one base)", client.calls)
	}
	if _, err := buildExamples(context.Background(), client, labelled, nil); err == nil {
		t.Fatal("unknown base error = nil")
	}
}
