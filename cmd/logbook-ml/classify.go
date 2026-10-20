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
	"logbook/internal/derived"
	"logbook/internal/enem"
	"logbook/internal/labeling"
	"logbook/internal/validity"
)

const (
	defaultFeaturesPath = "ml-experiments/features.jsonl"
	defaultModelPath    = "ml-experiments/validity-model.json"
	defaultReportPath   = "ml-experiments/validity-report.json"
)

func init() {
	register("classify-features", "embed labelled questions into classifier features (RF04)", runClassifyFeatures)
	register("classify-train", "compare baselines, Logistic Regression, KNN, Decision Tree (RF04)", runClassifyTrain)
}

// embedder is the slice of the Ollama client feature extraction needs.
type embedder interface {
	Embed(ctx context.Context, modelID string, texts []string) ([][]float32, error)
}

func runClassifyFeatures(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("classify-features", flag.ContinueOnError)
	labelledPath := fs.String("labelled", defaultLabelledPath, "labelled dataset from label-merge")
	basePath := fs.String("base", defaultBasePath, "base questions from derive-sample")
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

func buildExamples(ctx context.Context, client embedder, labelled []labeling.Labelled, bases []derived.BaseQuestion) ([]validity.Example, error) {
	byID := make(map[string]enem.Question, len(bases))
	for _, b := range bases {
		byID[b.Question.ID] = b.Question
	}
	cache := map[string][]float32{}
	embed := func(texts ...string) error {
		var missing []string
		for _, text := range texts {
			if _, ok := cache[text]; !ok {
				missing = append(missing, text)
				cache[text] = nil
			}
		}
		if len(missing) == 0 {
			return nil
		}
		vectors, err := client.Embed(ctx, ai.EmbedModel, missing)
		if err != nil {
			return fmt.Errorf("embed: %w", err)
		}
		if len(vectors) != len(missing) {
			return fmt.Errorf("embedder returned %d vectors, want %d", len(vectors), len(missing))
		}
		for i, text := range missing {
			cache[text] = vectors[i]
		}
		return nil
	}

	examples := make([]validity.Example, 0, len(labelled))
	for _, record := range labelled {
		base, ok := byID[record.BaseID]
		if !ok {
			return nil, fmt.Errorf("labelled item %s references unknown base %s", record.ItemID, record.BaseID)
		}
		correct, err := base.CorrectAlternative()
		if err != nil {
			return nil, err
		}
		var wrong []string
		for i, alternative := range base.Alternatives {
			if enem.AlternativeLetters[i] != base.AnswerKey {
				wrong = append(wrong, alternative)
			}
		}
		pair := record.Question + "\n" + record.Answer
		basePair := base.Stem + "\n" + correct
		if err := embed(append([]string{record.Question, record.Answer, pair, base.Stem, correct, basePair}, wrong...)...); err != nil {
			return nil, err
		}
		texts := validity.Texts{
			Question: cache[record.Question], Answer: cache[record.Answer], Pair: cache[pair],
			Stem: cache[base.Stem], Correct: cache[correct], BasePair: cache[basePair],
			QuestionText: record.Question, AnswerText: record.Answer,
		}
		for _, w := range wrong {
			texts.Wrong = append(texts.Wrong, cache[w])
		}
		examples = append(examples, validity.Example{
			ItemID: record.ItemID, BaseID: record.BaseID, Split: record.Split, Area: record.Area, Model: record.Model,
			Features: validity.Features(texts), Invalid: !record.Valid,
		})
	}
	return examples, nil
}

func runClassifyTrain(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("classify-train", flag.ContinueOnError)
	in := fs.String("features", defaultFeaturesPath, "feature JSONL from classify-features")
	folds := fs.Int("folds", 5, "cross-validation folds (grouped by base question)")
	seed := fs.Uint64("seed", 20261020, "fold assignment seed")
	modelOut := fs.String("model", defaultModelPath, "exported classifier for the app filter")
	reportOut := fs.String("report", defaultReportPath, "full report JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	examples, err := readJSONL[validity.Example](*in, false)
	if err != nil {
		return err
	}
	report, err := validity.Run(examples, *folds, *seed)
	if err != nil {
		return err
	}
	if err := writeJSONFile(*reportOut, report); err != nil {
		return err
	}
	classifier, err := report.Export()
	if err != nil {
		return err
	}
	if err := writeJSONFile(*modelOut, classifier); err != nil {
		return err
	}
	printValidityReport(stdout, report)
	fmt.Fprintf(stdout, "selected by CV: %s → %s\nreport: %s\n", report.Selected, *modelOut, *reportOut)
	return nil
}

func printValidityReport(w io.Writer, report validity.Report) {
	fmt.Fprintf(w, "dev %d / test %d examples, %d grouped folds, data: %s labels on %s\n",
		report.DevExamples, report.TestExamples, report.Folds, "human", dataKind(report.Synthetic))
	fmt.Fprintf(w, "%-20s %-28s %13s  %6s %6s %6s %6s %6s  %s\n", "family", "params", "cv F1", "F1", "prec", "recall", "PR-AUC", "Brier", "test 2024")
	for _, r := range report.Results {
		flags := ""
		if !r.Baseline {
			flags = fmt.Sprintf("beats baselines %s, recall≥0.80 %s", mark(r.BeatsBaselines), mark(r.MeetsRecall))
		}
		fmt.Fprintf(w, "%-20s %-28s %6.3f±%.3f  %6.3f %6.3f %6.3f %6.3f %6.3f  %s\n",
			r.Family, r.Params, r.CVF1Mean, r.CVF1Std, r.Test.F1, r.Test.Precision, r.Test.Recall, r.Test.PRAUC, r.Test.Brier, flags)
	}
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
