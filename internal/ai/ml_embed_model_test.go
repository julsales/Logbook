package ai

import (
	"testing"

	"github.com/Logbook-Team/logbook-ml/src/ml/vec"
)

// The ENEM classifier was trained on vectors from vec.EmbedModel; the app must
// embed with the same model or the downloaded classifier sees other features.
func TestEmbedModelMatchesMLModule(t *testing.T) {
	if EmbedModel != vec.EmbedModel {
		t.Fatalf("ai.EmbedModel = %q, ML module embeds with %q", EmbedModel, vec.EmbedModel)
	}
}
