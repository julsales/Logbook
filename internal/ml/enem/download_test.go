package enem

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeDatasetServer serves the two endpoints of the Hugging Face datasets
// server the downloader uses, with rows split into pages of pageSize.
func fakeDatasetServer(t *testing.T, rows map[string][]map[string]any, pageSize int) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/splits", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("dataset") != "maritaca-ai/enem" {
			http.Error(w, "unknown dataset", http.StatusNotFound)
			return
		}
		var splits []map[string]string
		for _, config := range []string{"2022", "2023"} {
			splits = append(splits, map[string]string{"config": config, "split": "train"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"splits": splits})
	})
	mux.HandleFunc("/rows", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		all := rows[q.Get("config")]
		offset, _ := strconv.Atoi(q.Get("offset"))
		end := min(offset+pageSize, len(all))
		page := []map[string]any{}
		for _, row := range all[offset:end] {
			page = append(page, map[string]any{"row": row})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"rows": page, "num_rows_total": len(all)})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func TestDownloaderWritesOneJSONLPerEditionAcrossPages(t *testing.T) {
	rows := map[string][]map[string]any{
		"2022": {{"id": "questao_01"}, {"id": "questao_02"}, {"id": "questao_03"}},
		"2023": {{"id": "questao_10", "exam": "2023-reaplicacao"}},
	}
	server := fakeDatasetServer(t, rows, 2)
	dir := t.TempDir()
	var steps []int
	d := Downloader{BaseURL: server.URL, Client: server.Client()}

	if err := d.Download(context.Background(), dir, func(done, total int) { steps = append(steps, done*10+total) }); err != nil {
		t.Fatalf("Download() error = %v", err)
	}

	got2022 := readLines(t, filepath.Join(dir, "2022.jsonl"))
	if len(got2022) != 3 {
		t.Fatalf("2022.jsonl has %d rows, want 3 across two pages", len(got2022))
	}
	var first map[string]any
	if err := json.Unmarshal([]byte(got2022[0]), &first); err != nil {
		t.Fatal(err)
	}
	if first["id"] != "questao_01" || first["exam"] != "2022" {
		t.Fatalf("first row = %v, want id questao_01 and exam defaulted to the edition", first)
	}
	got2023 := readLines(t, filepath.Join(dir, "2023.jsonl"))
	if len(got2023) != 1 || !strings.Contains(got2023[0], `"exam":"2023-reaplicacao"`) {
		t.Fatalf("2023.jsonl = %v, want the row's own exam kept", got2023)
	}
	if len(steps) == 0 || steps[len(steps)-1] != 22 {
		t.Fatalf("progress = %v, want it to end at 2 of 2 editions", steps)
	}
}

func TestDownloaderKeepsPreviousFileWhenAnEditionFails(t *testing.T) {
	dir := t.TempDir()
	previous := filepath.Join(dir, "2022.jsonl")
	if err := os.WriteFile(previous, []byte("{\"id\":\"old\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/splits", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"splits":[{"config":"2022","split":"train"}]}`))
	})
	mux.HandleFunc("/rows", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	err := Downloader{BaseURL: server.URL, Client: server.Client(), Retries: 1}.Download(context.Background(), dir, nil)
	if err == nil {
		t.Fatal("Download() error = nil, want the server failure")
	}
	if got := readLines(t, previous); len(got) != 1 || got[0] != `{"id":"old"}` {
		t.Fatalf("previous file = %v, want it untouched", got)
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, "*.part"))
	if len(leftovers) != 0 {
		t.Fatalf("partial files left behind: %v", leftovers)
	}
}

func TestDownloaderStopsWhenCanceled(t *testing.T) {
	server := fakeDatasetServer(t, map[string][]map[string]any{"2022": {{"id": "q"}}}, 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Downloader{BaseURL: server.URL, Client: server.Client()}.Download(ctx, t.TempDir(), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Download() error = %v, want context.Canceled", err)
	}
}

func readLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}
