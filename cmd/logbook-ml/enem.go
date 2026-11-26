package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"logbook/internal/ai"
	"logbook/internal/ml/enem"
)

func init() {
	register("enem-import", "import maritaca-ai/enem JSONL files and embed them (RF01)", runENEMImport)
}

func openENEM(path string) (*enem.Service, func(), error) {
	ws, err := openExperimentWorkspace(path)
	if err != nil {
		return nil, nil, err
	}
	service := enem.NewService(staticWorkspace{ws}, &ai.ChatClient{}, nil)
	return service, func() { _ = ws.Close() }, nil
}

func runENEMImport(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("enem-import", flag.ContinueOnError)
	wsPath := workspaceFlag(fs)
	dir := fs.String("dir", "", "directory with <year>.jsonl files from src/enem/enem_dataset.py")
	skipEmbed := fs.Bool("skip-embed", false, "store questions without calling Ollama")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" {
		return fmt.Errorf("-dir is required: %w", errUsage)
	}
	service, closeWS, err := openENEM(*wsPath)
	if err != nil {
		return err
	}
	defer closeWS()

	result, err := service.ImportDir(*dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "imported %d text-only questions from %d files (read %d, skipped %d with images, %d invalid)\n",
		result.Questions, result.Files, result.Stats.Read, result.Stats.SkippedImage, result.Stats.Invalid)

	counts, err := service.Counts()
	if err != nil {
		return err
	}
	total := 0
	for _, c := range counts {
		fmt.Fprintf(stdout, "  %d %-11s %d\n", c.Year, c.Area, c.Count)
		total += c.Count
	}
	fmt.Fprintf(stdout, "stored: %d questions\n", total)

	if *skipEmbed {
		return nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	embedded, err := service.EmbedMissing(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "embedded %d questions with %s\n", embedded, ai.EmbedModel)
	return nil
}
