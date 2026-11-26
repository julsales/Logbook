package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRejectsUnknownAndMissingCommands(t *testing.T) {
	if err := run(nil, &bytes.Buffer{}); !errors.Is(err, errUsage) {
		t.Fatalf("run(nil) error = %v, want usage", err)
	}
	if err := run([]string{"nope"}, &bytes.Buffer{}); !errors.Is(err, errUsage) {
		t.Fatalf("run(nope) error = %v, want usage", err)
	}
}

func TestENEMImportStoresQuestionsInExperimentWorkspace(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "data")
	if err := os.MkdirAll(data, 0o700); err != nil {
		t.Fatal(err)
	}
	line := `{"id":"questao_140","question":"Quanto é 2+2?","alternatives":["1","2","3","4","5"],"label":"D"}`
	if err := os.WriteFile(filepath.Join(data, "2024.jsonl"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := run([]string{"enem-import", "-workspace", filepath.Join(dir, "ws", "w.sqlite3"), "-dir", data, "-skip-embed"}, &out)
	if err != nil {
		t.Fatalf("enem-import error = %v", err)
	}
	if !strings.Contains(out.String(), "2024 matematica  1") || !strings.Contains(out.String(), "stored: 1 questions") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestTrimUnfinishedTailKeepsCompleteRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "derived.jsonl")
	if err := os.WriteFile(path, []byte("{\"model\":\"a\"}\n{\"model\":\"b\""), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := trimUnfinishedTail(path); err != nil {
		t.Fatal(err)
	}
	got, err := readJSONL[struct{ Model string }](path, true)
	if err != nil || len(got) != 1 || got[0].Model != "a" {
		t.Fatalf("after trim = %+v, %v", got, err)
	}
	if err := trimUnfinishedTail(filepath.Join(t.TempDir(), "missing.jsonl")); err != nil {
		t.Fatalf("trim(missing) = %v", err)
	}
}

func TestReadJSONLStillRejectsMalformedMiddleRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "derived.jsonl")
	if err := os.WriteFile(path, []byte("{\"model\":\"a\"\n{\"model\":\"b\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := trimUnfinishedTail(path); err != nil {
		t.Fatal(err)
	}
	if _, err := readJSONL[struct{ Model string }](path, true); err == nil {
		t.Fatal("readJSONL(malformed middle) error = nil")
	}
}

func TestTrimUnfinishedTailKeepsCompleteFinalRecord(t *testing.T) {
	path := filepath.Join(t.TempDir(), "derived.jsonl")
	if err := os.WriteFile(path, []byte("{\"model\":\"a\"}\n{\"model\":\"b\"}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := trimUnfinishedTail(path); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "{\"model\":\"a\"}\n{\"model\":\"b\"}\n" {
		t.Fatalf("after trim = %q, %v", got, err)
	}
}
