package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"logbook/internal/ai"
	"logbook/internal/chat"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

var (
	defaultBasePath    = mlData("base-questions.jsonl")
	defaultDerivedPath = mlData("derived.jsonl")
)

var newCompleter = func() derived.Completer {
	return chat.ChatClientAdapter{Client: &ai.ChatClient{}}
}

func init() {
	register("derive-sample", "draw the stratified dev (2009–2017, 2022, 2023, 2025) and test (2024) base questions (RF02)", runDeriveSample)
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

