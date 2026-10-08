package studytoolseval

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReportIsDeterministicAndContainsNoPrivateContent(t *testing.T) {
	dir := t.TempDir()
	report := Report{
		Version:     1,
		Repetitions: 3,
		Models:      []string{"gemma3:4b"},
		Skipped:     []SkippedModel{{Name: "nomic-embed-text", Reason: "embedding_only"}},
		Results:     []Result{{Model: "gemma3:4b", Transport: string(TransportToolCalling), Fixture: "flashcards", Repetition: 1, Scores: Score{SchemaValid: true}}},
	}
	reportDir := filepath.Join(dir, "results")
	paths, err := WriteReport(reportDir, report)
	if err != nil {
		t.Fatalf("WriteReport() error = %v", err)
	}
	jsonBytes, err := os.ReadFile(paths.JSON)
	if err != nil {
		t.Fatal(err)
	}
	mdBytes, err := os.ReadFile(paths.Markdown)
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{string(jsonBytes), string(mdBytes)} {
		if strings.Contains(raw, "private note") || strings.Contains(raw, "raw model response") {
			t.Fatalf("report leaked private content: %q", raw)
		}
	}
	if !strings.Contains(string(mdBytes), "gemma3:4b") || !strings.Contains(string(mdBytes), "embedding_only") {
		t.Fatalf("markdown report missing summary: %s", mdBytes)
	}
	if !strings.Contains(string(mdBytes), "Model / transport summary") || !strings.Contains(string(mdBytes), "Pass rate") || !strings.Contains(string(mdBytes), "Median wall ms") {
		t.Fatalf("markdown report missing model/transport summary: %s", mdBytes)
	}
	if !strings.Contains(string(mdBytes), "Measured wall latency excludes one discarded warm-up per installed model and its initial model-load time") {
		t.Fatalf("markdown report missing warm-up latency methodology: %s", mdBytes)
	}
	first := string(jsonBytes)
	if _, err := WriteReport(reportDir, report); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(paths.JSON)
	if first != string(second) {
		t.Fatal("JSON report changed between identical writes")
	}
}

func TestWriteReportRecommendsHighestPassRateThenLowestMedianLatency(t *testing.T) {
	report := Report{Version: 1, Repetitions: 2, Models: []string{"slow:1b", "fast:1b"}, Results: []Result{
		{Model: "slow:1b", Transport: string(TransportToolCalling), Fixture: "a", Repetition: 1, Success: true, Metrics: Metrics{WallDurationMS: 10}},
		{Model: "slow:1b", Transport: string(TransportToolCalling), Fixture: "a", Repetition: 2, Success: true, Metrics: Metrics{WallDurationMS: 20}},
		{Model: "fast:1b", Transport: string(TransportStructured), Fixture: "a", Repetition: 1, Success: true, Metrics: Metrics{WallDurationMS: 2}},
		{Model: "fast:1b", Transport: string(TransportStructured), Fixture: "a", Repetition: 2, Success: false, Metrics: Metrics{WallDurationMS: 1}},
	}}
	got := normalizedReport(report)
	if got.Recommendation.Model != "slow:1b" || got.Recommendation.Transport != string(TransportToolCalling) {
		t.Fatalf("recommendation = %+v, want slow tool calling", got.Recommendation)
	}
	if got.Recommendation.PassRate != 1 || got.Recommendation.MedianWallMS != 15 {
		t.Fatalf("recommendation metrics = %+v, want rate 1 median 15", got.Recommendation)
	}
	markdown := markdownReport(got)
	if !strings.Contains(markdown, "Best measured pair is `slow:1b` via `tool_calling`") || strings.Contains(markdown, "Use `slow:1b`") {
		t.Fatalf("markdown recommendation = %s", markdown)
	}
	if len(got.Summaries) != 2 || got.Summaries[1].PassRate != 1 || got.Summaries[1].MedianWallMS != 15 {
		t.Fatalf("summaries = %+v, want deterministic per-transport summary", got.Summaries)
	}
}
