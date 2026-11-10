package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	"logbook/internal/ml/enem"
	"logbook/internal/ml/socratic"
)

func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return records
}

func TestBlindSheetHidesWhichModelWroteEachReply(t *testing.T) {
	dir := t.TempDir()
	scenarios := []enem.Question{{ID: "q1", Stem: "Enunciado 1"}, {ID: "q2", Stem: "Enunciado 2"}, {ID: "q3", Stem: "Enunciado 3"}, {ID: "q4", Stem: "Enunciado 4"}}
	var rows []socratic.Row
	for _, q := range scenarios {
		rows = append(rows, socratic.Row{QuestionID: q.ID, WithReply: "with " + q.ID, WithoutReply: "without " + q.ID})
	}
	sheetPath, keyPath := filepath.Join(dir, "sheet.csv"), filepath.Join(dir, "key.csv")
	if err := writeBlindSheet(sheetPath, keyPath, scenarios, rows, 7); err != nil {
		t.Fatal(err)
	}
	sheet, key := readCSV(t, sheetPath), readCSV(t, keyPath)
	if len(sheet) != 5 || len(key) != 5 || sheet[0][6] != "nota_a" {
		t.Fatalf("sheet = %v, key = %v", sheet, key)
	}
	for _, header := range sheet[0] {
		if header == "model" || header == "modelo" {
			t.Fatal("the blind sheet names the model")
		}
	}
	swapped := 0
	for i := 1; i < len(sheet); i++ {
		id, a, b := sheet[i][0], sheet[i][4], sheet[i][5]
		if key[i][0] != id {
			t.Fatalf("key row %d is %s, sheet row is %s", i, key[i][0], id)
		}
		wantA := map[string]string{"with": "with " + id, "without": "without " + id}[key[i][1]]
		wantB := map[string]string{"with": "with " + id, "without": "without " + id}[key[i][2]]
		if a != wantA || b != wantB {
			t.Fatalf("row %s: a=%q b=%q key=%v", id, a, b, key[i])
		}
		if key[i][1] == "without" {
			swapped++
		}
	}
	if swapped == 0 || swapped == 4 {
		t.Fatalf("order not randomized: %d of 4 swapped", swapped)
	}
}
