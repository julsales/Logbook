package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"time"

	"logbook/internal/ai"
	"logbook/internal/chat"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

const (
	planBModel          = "qwen3:1.7b"
	tutorTargetSeconds  = 10.0
	tutorStudentMessage = "Não sei por onde começar esta questão. Pode me ajudar?"
)

type benchMachine struct {
	OS     string  `json:"os"`
	Arch   string  `json:"arch"`
	CPUs   int     `json:"cpus"`
	RAMGB  float64 `json:"ramGB"`
	VRAMGB float64 `json:"vramGB"`
}

type tutorReport struct {
	Replies       int     `json:"replies"`
	Errors        int     `json:"errors"`
	MedianSeconds float64 `json:"medianSeconds"`
	P90Seconds    float64 `json:"p90Seconds"`
	TargetSeconds float64 `json:"targetSeconds"`
	MeetsLatency  bool    `json:"meetsLatency"`
}

type benchReport struct {
	RanAt   string              `json:"ranAt"`
	Model   string              `json:"model"`
	Machine benchMachine        `json:"machine"`
	Derive  derived.ModelReport `json:"derive"`
	Tutor   tutorReport         `json:"tutor"`
}

func init() {
	register("bench", "time derived questions and tutor replies on this machine (LOG-24)", runBench)
}

func runBench(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	in := fs.String("base", defaultBasePath, "base questions drawn by Logbook-ML (src/geracao/geracao.py amostra)")
	model := fs.String("model", planBModel, "Ollama model to time")
	n := fs.Int("n", 10, "base questions to time")
	out := fs.String("out", mlData("bench.json"), "JSON report")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := ai.ValidateModelID(*model); err != nil {
		return fmt.Errorf("model %q: %w", *model, err)
	}
	bases, err := readJSONL[derived.BaseQuestion](*in, false)
	if err != nil {
		return err
	}
	bases = bases[:min(*n, len(bases))]

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	completer := newCompleter()
	generator := derived.Generator{Completer: completer}
	generations := make([]derived.Generation, 0, len(bases))
	tutor := tutorReport{TargetSeconds: tutorTargetSeconds}
	var tutorSeconds []float64
	for _, base := range bases {
		generation, err := generator.Generate(ctx, base.Question, base.Split, *model)
		if err != nil {
			return err
		}
		generations = append(generations, generation)
		seconds, err := timeTutorReply(ctx, completer, *model, base.Question)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			tutor.Errors++
			continue
		}
		tutorSeconds = append(tutorSeconds, seconds)
		fmt.Fprintf(stdout, "%s derive=%.1fs tutor=%.1fs\n", base.Question.ID, generation.Seconds, seconds)
	}
	tutor.Replies = len(tutorSeconds)
	tutor.MedianSeconds = derived.Percentile(tutorSeconds, 0.5)
	tutor.P90Seconds = derived.Percentile(tutorSeconds, 0.9)
	tutor.MeetsLatency = tutor.Replies > 0 && tutor.Errors == 0 && tutor.MedianSeconds <= tutorTargetSeconds

	hardware := ai.ProbeHardware()
	report := benchReport{
		RanAt:   time.Now().UTC().Format(time.RFC3339),
		Model:   *model,
		Machine: benchMachine{OS: runtime.GOOS, Arch: runtime.GOARCH, CPUs: runtime.NumCPU(), RAMGB: hardware.RAMGB, VRAMGB: hardware.VRAMGB},
		Tutor:   tutor,
	}
	if reports := derived.Summarize(generations); len(reports) == 1 {
		report.Derive = reports[0]
	}
	if err := writeJSONFile(*out, report); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "machine %s/%s cpus=%d ram=%.1fGB vram=%.1fGB model=%s\n", report.Machine.OS, report.Machine.Arch, report.Machine.CPUs, report.Machine.RAMGB, report.Machine.VRAMGB, report.Model)
	fmt.Fprintf(stdout, "derive n=%d median=%.1fs p90=%.1fs target≤%.0fs %s\n", report.Derive.Generations, report.Derive.MedianSeconds, report.Derive.P90Seconds, derived.LatencyTargetSeconds, mark(report.Derive.MeetsLatency))
	fmt.Fprintf(stdout, "tutor  n=%d median=%.1fs p90=%.1fs target≤%.0fs %s\n", tutor.Replies, tutor.MedianSeconds, tutor.P90Seconds, tutorTargetSeconds, mark(tutor.MeetsLatency))
	fmt.Fprintf(stdout, "wrote %s\n", *out)
	return nil
}

func timeTutorReply(ctx context.Context, completer derived.Completer, model string, question enem.Question) (float64, error) {
	document, err := derived.Document(question)
	if err != nil {
		return 0, err
	}
	instructions, _ := chat.BuildInstructions(chat.ModeSocratic, tutorStudentMessage)
	started := time.Now()
	_, err = completer.Complete(ctx, model, instructions, document)
	return time.Since(started).Seconds(), err
}
