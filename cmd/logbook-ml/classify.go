package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	"logbook/internal/ai"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/labeling"
	"logbook/internal/ml/validity"
)

// The features are the training data of the questao_valida classifier. The
// classifier itself is trained in Logbook-ML (src/enem/treino.py), which
// reads this file and writes validity-model.json for enem-model-pack.
var (
	defaultFeaturesPath = mlData("features.jsonl")
	defaultModelPath    = mlData("validity-model.json")
)

func init() {
	register("classify-features", "embed labelled questions into the classifier features Logbook-ML trains on (RF04)", runClassifyFeatures)
}

func runClassifyFeatures(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("classify-features", flag.ContinueOnError)
	labelledPath := fs.String("labelled", defaultLabelledPath, "labelled dataset from Logbook-ML (src/geracao/rotulagem.py juntar)")
	basePath := fs.String("base", defaultBasePath, "base questions drawn by Logbook-ML (src/geracao/geracao.py amostra)")
	out := fs.String("out", defaultFeaturesPath, "feature JSONL")
	if err := fs.Parse(args); err != nil {
		return err
	}
	labelled, err := readJSONL[labeling.Labelled](*labelledPath, false)
	if err != nil {
		return err
	}
	bases, err := readJSONL[derived.BaseQuestion](*basePath, false)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	examples, err := buildExamples(ctx, &ai.ChatClient{}, labelled, bases)
	if err != nil {
		return err
	}
	if err := writeJSONL(*out, examples); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "wrote %d feature vectors (%d features) to %s\n", len(examples), len(validity.FeatureNames), *out)
	return nil
}

// buildExamples scores each base question's labelled pairs in one batch,
// through the same validity.PairFeatures the app filter uses.
func buildExamples(ctx context.Context, client validity.Embedder, labelled []labeling.Labelled, bases []derived.BaseQuestion) ([]validity.Example, error) {
	byID := make(map[string]enem.Question, len(bases))
	for _, b := range bases {
		byID[b.Question.ID] = b.Question
	}
	byBase := map[string][]int{}
	for i, record := range labelled {
		if _, ok := byID[record.BaseID]; !ok {
			return nil, fmt.Errorf("labelled item %s references unknown base %s", record.ItemID, record.BaseID)
		}
		byBase[record.BaseID] = append(byBase[record.BaseID], i)
	}

	examples := make([]validity.Example, len(labelled))
	for baseID, index := range byBase {
		pairs := make([]derived.Pair, len(index))
		for j, i := range index {
			pairs[j] = derived.Pair{Question: labelled[i].Question, Answer: labelled[i].Answer}
		}
		features, err := validity.PairFeatures(ctx, client, byID[baseID], pairs)
		if err != nil {
			return nil, err
		}
		for j, i := range index {
			record := labelled[i]
			examples[i] = validity.Example{
				ItemID: record.ItemID, BaseID: record.BaseID, Split: record.Split, Area: record.Area, Model: record.Model,
				Features: features[j], Invalid: !record.Valid,
			}
		}
	}
	return examples, nil
}

func writeJSONFile(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}
