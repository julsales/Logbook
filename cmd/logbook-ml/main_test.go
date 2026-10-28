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

func TestParseFilter(t *testing.T) {
	filter, err := parseFilter("2022, 2023", "Matemática")
	if err != nil || len(filter.Years) != 2 || filter.Area != "matematica" {
		t.Fatalf("parseFilter = %+v, %v", filter, err)
	}
	if _, err := parseFilter("", "artes"); err == nil {
		t.Fatal("parseFilter(artes) error = nil")
	}
}

func TestRetrieveDefaultsToDevelopmentEditions(t *testing.T) {
	filter, err := parseFilter(defaultDevYears, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, year := range filter.Years {
		if year == 2024 {
			t.Fatalf("default retrieval years %v include the 2024 test edition", filter.Years)
		}
	}
	if len(filter.Years) != 2 {
		t.Fatalf("default retrieval years = %v, want 2022 and 2023", filter.Years)
	}
}
