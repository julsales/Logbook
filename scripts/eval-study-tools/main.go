// Command eval-study-tools runs the opt-in local-model study-tool evaluation.
// It is intentionally not part of ordinary go test or application startup.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"logbook/internal/studytoolseval"
)

func main() {
	var outputDir, host string
	var repetitions int
	var timeout time.Duration
	flag.StringVar(&outputDir, "output-dir", "", "directory for JSON and Markdown reports (required)")
	flag.StringVar(&host, "host", "127.0.0.1:11434", "literal Ollama loopback host")
	flag.IntVar(&repetitions, "repetitions", studytoolseval.DefaultRepetitions, "repetitions per model, fixture, and transport")
	flag.DurationVar(&timeout, "timeout", 2*time.Minute, "per-request timeout")
	flag.Parse()
	if outputDir == "" {
		fmt.Fprintln(os.Stderr, "-output-dir is required")
		os.Exit(2)
	}
	report, err := studytoolseval.Run(context.Background(), studytoolseval.Config{Host: host, Repetitions: repetitions, Timeout: timeout})
	if err != nil {
		fmt.Fprintf(os.Stderr, "study-tool evaluation failed: %v\n", err)
		os.Exit(1)
	}
	paths, err := studytoolseval.WriteReport(outputDir, report)
	if err != nil {
		fmt.Fprintf(os.Stderr, "write study-tool evaluation report: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("JSON: %s\nMarkdown: %s\n", paths.JSON, paths.Markdown)
}
