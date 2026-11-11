package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"logbook/internal/ai"
	"logbook/internal/chat"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

const (
	defaultBasePath    = "ml/experiments/base-questions.jsonl"
	defaultDerivedPath = "ml/experiments/derived.jsonl"
)

var newCompleter = func() derived.Completer {
	return chat.ChatClientAdapter{Client: &ai.ChatClient{}}
}

func init() {
	register("derive-sample", "draw the stratified dev (2009–2017, 2022, 2023, 2025) and test (2024) base questions (RF02)", runDeriveSample)
	register("derive-generate", "generate three derived questions per base question and model (RF02)", runDeriveGenerate)
	register("derive-report", "format, diversity, and latency report per model (RF02)", runDeriveReport)
}

func runDeriveSample(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("derive-sample", flag.ContinueOnError)
	wsPath := workspaceFlag(fs)
	out := fs.String("out", defaultBasePath, "output JSONL of base questions")
	devYears := fs.String("dev-years", "2009,2010,2011,2012,2013,2014,2015,2016,2017,2022,2023,2025", "editions for development")
	testYears := fs.String("test-years", "2024", "editions for the single held-out test")
	devN := fs.Int("dev", 100, "development base questions")
	testN := fs.Int("test", 48, "test base questions")
	seed := fs.Uint64("seed", 20261020, "sampling seed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dev, err := splitInts(*devYears)
	if err != nil {
		return err
	}
	test, err := splitInts(*testYears)
	if err != nil {
		return err
	}
	if *devN < 0 || *testN < 0 {
		return fmt.Errorf("-dev and -test must not be negative")
	}
	if overlaps(dev, test) {
		return fmt.Errorf("dev and test editions overlap; the test edition must be a separate later window")
	}

	ws, err := openExperimentWorkspace(*wsPath)
	if err != nil {
		return err
	}
	defer ws.Close()
	questions, err := enem.NewService(staticWorkspace{ws}, nil, nil).List(enem.Filter{})
	if err != nil {
		return err
	}
	splits := derived.BuildSplits(questions, dev, test, *devN, *testN, *seed)
	counts := map[string]map[enem.Area]int{}
	totals := map[string]int{}
	for _, item := range splits {
		if counts[item.Split] == nil {
			counts[item.Split] = map[enem.Area]int{}
		}
		counts[item.Split][item.Question.Area]++
		totals[item.Split]++
	}
	// Check before writing so a short sample never replaces a complete one.
	if totals[derived.SplitDev] < *devN {
		return fmt.Errorf("dev split has %d questions for -dev %d; import more of %s", totals[derived.SplitDev], *devN, *devYears)
	}
	if totals[derived.SplitTest] < *testN {
		return fmt.Errorf("test split has %d questions for -test %d; import more of %s", totals[derived.SplitTest], *testN, *testYears)
	}
	if err := writeJSONL(*out, splits); err != nil {
		return err
	}
	for _, split := range []string{derived.SplitDev, derived.SplitTest} {
		fmt.Fprintf(stdout, "%-4s", split)
		for _, area := range enem.Areas {
			fmt.Fprintf(stdout, " %s=%d", area, counts[split][area])
		}
		fmt.Fprintln(stdout)
	}
	fmt.Fprintf(stdout, "wrote %d base questions to %s\n", len(splits), *out)
	return nil
}

func runDeriveGenerate(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("derive-generate", flag.ContinueOnError)
	in := fs.String("base", defaultBasePath, "base questions from derive-sample")
	out := fs.String("out", defaultDerivedPath, "generations JSONL (appended; existing pairs are skipped)")
	models := fs.String("models", "qwen3:4b,qwen3:1.7b", "comma-separated Ollama models")
	limit := fs.Int("limit", 0, "stop after this many new generations (0 = all)")
	timeout := fs.Duration("timeout", 10*time.Minute, "per-generation limit; a timed-out generation counts as a model failure (0 = none)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	modelIDs, err := parseModels(*models)
	if err != nil {
		return err
	}
	bases, err := readJSONL[derived.BaseQuestion](*in, false)
	if err != nil {
		return err
	}
	if err := trimUnfinishedTail(*out); err != nil {
		return err
	}
	done, err := readJSONL[derived.Generation](*out, true)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, g := range done {
		seen[g.Key()] = true
	}

	appender, err := openAppender(*out)
	if err != nil {
		return err
	}
	defer appender.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	generator := derived.Generator{Completer: newCompleter(), Timeout: *timeout}
	created := 0
	for _, model := range modelIDs {
		for _, base := range bases {
			if *limit > 0 && created >= *limit {
				break
			}
			key := derived.Generation{Model: model, BaseID: base.Question.ID}.Key()
			if seen[key] {
				continue
			}
			generation, err := generator.Generate(ctx, base.Question, base.Split, model)
			if err != nil {
				return err
			}
			if err := appender.Append(generation); err != nil {
				return err
			}
			seen[key] = true
			created++
			fmt.Fprintf(stdout, "%s %s format=%t diverse=%t %.1fs\n", model, base.Question.ID, generation.FormatValid, generation.Diverse, generation.Seconds)
		}
	}
	fmt.Fprintf(stdout, "generated %d new triples into %s\n", created, *out)
	return nil
}

func runDeriveReport(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("derive-report", flag.ContinueOnError)
	in := fs.String("in", defaultDerivedPath, "generations JSONL")
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	if err := fs.Parse(args); err != nil {
		return err
	}
	generations, err := readJSONL[derived.Generation](*in, false)
	if err != nil {
		return err
	}
	reports := derived.Summarize(generations)
	if *asJSON {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(reports)
	}
	fmt.Fprintf(stdout, "%-12s %-5s %5s %13s %16s %9s %9s  data\n", "model", "split", "n", "format(≥95%)", "diversity(≥90%)", "median s", "p90 s")
	for _, r := range reports {
		fmt.Fprintf(stdout, "%-12s %-5s %5d %12.1f%%%s %15.1f%%%s %9.1f %9.1f  %s\n",
			r.Model, r.Split, r.Generations, 100*r.FormatRate, mark(r.MeetsFormat), 100*r.DiversityRate, mark(r.MeetsDiversity),
			r.MedianSeconds, r.P90Seconds, dataKind(r.Synthetic))
	}
	return nil
}

// parseModels validates a comma-separated model list and drops repeats, so a
// model named twice is not run twice.
func parseModels(list string) ([]string, error) {
	var models []string
	seen := map[string]bool{}
	for _, model := range strings.Split(list, ",") {
		model = strings.TrimSpace(model)
		if err := ai.ValidateModelID(model); err != nil {
			return nil, fmt.Errorf("model %q: %w", model, err)
		}
		if !seen[model] {
			seen[model] = true
			models = append(models, model)
		}
	}
	return models, nil
}

func overlaps(a, b []int) bool {
	set := map[int]bool{}
	for _, v := range a {
		set[v] = true
	}
	for _, v := range b {
		if set[v] {
			return true
		}
	}
	return false
}

func mark(ok bool) string {
	if ok {
		return "✓"
	}
	return "✗"
}

func dataKind(synthetic bool) string {
	if synthetic {
		return "synthetic (LLM-generated)"
	}
	return "real"
}
