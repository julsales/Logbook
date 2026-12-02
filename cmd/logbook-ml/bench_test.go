package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

type scriptedCompleter struct {
	instructions []string
}

func (c *scriptedCompleter) Complete(_ context.Context, _, instructions, _ string) (string, error) {
	c.instructions = append(c.instructions, instructions)
	if instructions == derived.Instructions() {
		return `[{"pergunta":"Qual organela produz ATP?","alternativas":["Ribossomo", "Mitocôndria", "Lisossomo", "Núcleo", "Vacúolo"],"correta":"B"},{"pergunta":"Onde ocorre a fotossíntese?","alternativas":["Mitocôndria", "Núcleo", "Ribossomo", "Cloroplasto", "Vacúolo"],"correta":"D"},{"pergunta":"Qual gás a planta libera?","alternativas":["Oxigênio", "Metano", "Nitrogênio", "Hidrogênio", "Hélio"],"correta":"A"}]`, nil
	}
	return "O que a questão pede?", nil
}

func useCompleter(t *testing.T, completer derived.Completer) {
	t.Helper()
	previous := newCompleter
	newCompleter = func() derived.Completer { return completer }
	t.Cleanup(func() { newCompleter = previous })
}

func testQuestion(id string, area enem.Area) enem.Question {
	return enem.Question{ID: id, Year: 2023, Area: area, Stem: "Enunciado " + id, Alternatives: []string{"a", "b", "c", "d", "e"}, AnswerKey: "C"}
}

func writeBaseFile(t *testing.T, path string, questions ...enem.Question) {
	t.Helper()
	bases := make([]derived.BaseQuestion, 0, len(questions))
	for _, q := range questions {
		bases = append(bases, derived.BaseQuestion{Split: derived.SplitDev, Question: q})
	}
	if err := writeJSONL(path, bases); err != nil {
		t.Fatal(err)
	}
}

func TestBenchReportsMachineDeriveAndTutorLatency(t *testing.T) {
	completer := &scriptedCompleter{}
	useCompleter(t, completer)
	dir := t.TempDir()
	base := filepath.Join(dir, "base.jsonl")
	writeBaseFile(t, base, testQuestion("q1", enem.AreaNatureza), testQuestion("q2", enem.AreaHumanas), testQuestion("q3", enem.AreaMatematica))
	out := filepath.Join(dir, "bench.json")

	var stdout bytes.Buffer
	if err := run([]string{"bench", "-base", base, "-n", "2", "-out", out}, &stdout); err != nil {
		t.Fatalf("bench error = %v", err)
	}

	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var report benchReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if report.Model != "qwen3:1.7b" || report.Machine.CPUs <= 0 || report.Machine.OS == "" || report.Machine.Arch == "" {
		t.Fatalf("machine/model = %+v", report)
	}
	if report.Derive.Generations != 2 || report.Derive.FormatValid != 2 || !report.Derive.MeetsLatency {
		t.Fatalf("derive = %+v", report.Derive)
	}
	if report.Tutor.Replies != 2 || !report.Tutor.MeetsLatency || report.Tutor.TargetSeconds != 10 {
		t.Fatalf("tutor = %+v", report.Tutor)
	}
	if len(completer.instructions) != 4 || !strings.Contains(completer.instructions[1], "Socratic") {
		t.Fatalf("instructions = %q", completer.instructions)
	}
	if !strings.Contains(stdout.String(), "derive") || !strings.Contains(stdout.String(), "tutor") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}
