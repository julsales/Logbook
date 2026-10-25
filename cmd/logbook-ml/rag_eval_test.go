package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"logbook/internal/ai"
	"logbook/internal/enem"
	"logbook/internal/rageval"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRAGEvalPipelineUsesRealServicesAndRequiresHumanSheets(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []any{}})
		case "/api/embed":
			var request struct {
				Input []string `json:"input"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				return
			}
			vectors := make([][]float32, len(request.Input))
			for i := range vectors {
				vectors[i] = []float32{1, 0, 0}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": vectors})
		case "/v1/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": "ATP stores energy."}}}})
		default:
			t.Errorf("unexpected model path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	previous := newRAGEvalClient
	newRAGEvalClient = func() *ai.ChatClient {
		return &ai.ChatClient{Host: strings.TrimPrefix(server.URL, "http://"), HTTPClient: server.Client()}
	}
	defer func() { newRAGEvalClient = previous }()
	dir := t.TempDir()
	wsPath := filepath.Join(dir, "experiment.sqlite3")
	docs := filepath.Join(dir, "corpus")
	if err := os.Mkdir(docs, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docs, "energy.md"), []byte("# Energy\n\nATP stores energy."), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if err := run([]string{"rag-index", "-workspace", wsPath, "-dir", docs}, &stdout); err != nil {
		t.Fatal(err)
	}
	ws, err := openExperimentWorkspace(wsPath)
	if err != nil {
		t.Fatal(err)
	}
	questionFile := filepath.Join(dir, "2023.jsonl")
	if err := os.WriteFile(questionFile, []byte(`{"id":"questao_100","question":"ATP stores energy.","alternatives":["a","b","c","d","e"],"label":"A"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	service := enem.NewService(staticWorkspace{ws}, newRAGEvalClient(), nil)
	if _, err := service.ImportFiles([]string{questionFile}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.EmbedMissing(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := ws.Close(); err != nil {
		t.Fatal(err)
	}
	candidates := func(n int) []rageval.Case {
		var rows []rageval.Case
		for i := 0; i < n; i++ {
			rows = append(rows, rageval.Case{ID: fmt.Sprint(i), Query: fmt.Sprintf("Question %d", i), DataKind: "synthetic"})
		}
		return rows
	}
	enemPath, chatPath := filepath.Join(dir, "enem.jsonl"), filepath.Join(dir, "chat.jsonl")
	if err := writeEvalJSONL(enemPath, candidates(40)); err != nil {
		t.Fatal(err)
	}
	if err := writeEvalJSONL(chatPath, candidates(20)); err != nil {
		t.Fatal(err)
	}
	common := []string{"rag-eval", "-workspace", wsPath, "-enem-queries", enemPath, "-chat-queries", chatPath}
	before := requests
	if err := run(append(append([]string{}, common...), "-out", filepath.Join(dir, "invalid")), &stdout); err == nil {
		t.Fatal("unreviewed queries evaluated")
	}
	if requests != before {
		t.Fatal("model called before annotation gate")
	}
	inventory := filepath.Join(dir, "annotation")
	if err := run(append(append([]string{}, common...), "-prepare", "-out", inventory), &stdout); err != nil {
		t.Fatal(err)
	}
	if requests != before {
		t.Fatal("prepare called model")
	}
	enemRows, err := readEvalJSONL[rageval.Case](filepath.Join(inventory, "enem-queries.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	chatRows, err := readEvalJSONL[rageval.Case](filepath.Join(inventory, "chat-queries.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	questions, err := readEvalJSONL[enem.Question](filepath.Join(inventory, "enem-corpus.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	sources, err := readEvalJSONL[rageval.Source](filepath.Join(inventory, "chat-corpus.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	fill := func(rows []rageval.Case, id string) {
		for i := range rows {
			rows[i].Relevant = []string{id}
			rows[i].Reviewed = true
			rows[i].JudgedBy = "synthetic-test-fixture"
		}
	}
	fill(enemRows, questions[0].ID)
	fill(chatRows, sources[0].ID)
	judgedENEM, judgedChat := filepath.Join(dir, "judged-enem.jsonl"), filepath.Join(dir, "judged-chat.jsonl")
	if err := writeEvalJSONL(judgedENEM, enemRows); err != nil {
		t.Fatal(err)
	}
	if err := writeEvalJSONL(judgedChat, chatRows); err != nil {
		t.Fatal(err)
	}
	result := filepath.Join(dir, "run")
	if err := run([]string{"rag-eval", "-workspace", wsPath, "-enem-queries", judgedENEM, "-chat-queries", judgedChat, "-revision", "synthetic-fixture", "-corpus-kind", "synthetic", "-out", result}, &stdout); err != nil {
		t.Fatal(err)
	}
	var evidence ragEvalRun
	if err := readEvalJSON(filepath.Join(result, "run.json"), &evidence); err != nil {
		t.Fatal(err)
	}
	if len(evidence.Answers) != 20 || evidence.ENEM.HitAt8 != 1 || evidence.Chat.MRR != 1 || evidence.CorpusKind != "synthetic" {
		t.Fatalf("unexpected synthetic fixture result: %+v", evidence)
	}
	a, err := readJudgments(filepath.Join(result, "rater-a.csv"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := readJudgments(filepath.Join(result, "rater-b.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rageval.ScoreHuman(evidence.ID, evidence.Answers, a, b); err == nil {
		t.Fatal("empty CSV accepted")
	}
	yes, five := true, 5
	for _, sheet := range [][]rageval.Judgment{a, b} {
		for i := range sheet {
			sheet[i].Faithful = &yes
			sheet[i].Relevance = &five
			for j := range sheet[i].Citations {
				sheet[i].Citations[j].Supported = &yes
				sheet[i].Citations[j].Sentence = "ATP stores energy."
			}
		}
	}
	aFile, bFile := filepath.Join(dir, "filled-a.csv"), filepath.Join(dir, "filled-b.csv")
	if err := writeJudgmentCSV(aFile, a); err != nil {
		t.Fatal(err)
	}
	if err := writeJudgmentCSV(bFile, b); err != nil {
		t.Fatal(err)
	}
	reportFile := filepath.Join(dir, "report.json")
	if err := run([]string{"rag-score", "-run", filepath.Join(result, "run.json"), "-a", aFile, "-b", bFile, "-out", reportFile}, &stdout); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(reportFile)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte("ATP stores energy")) || !bytes.Contains(raw, []byte(`"targets_met": true`)) || !bytes.Contains(raw, []byte(`"corpus_kind": "synthetic"`)) {
		t.Fatal("aggregate leaked content or omitted targets/provenance")
	}
	evidence.Answers[0].Body = "tampered evidence"
	tampered := filepath.Join(dir, "tampered.json")
	if err := writeEvalJSON(tampered, evidence); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"rag-score", "-run", tampered, "-a", aFile, "-b", bFile, "-out", filepath.Join(dir, "tampered-report.json")}, &stdout); err == nil {
		t.Fatal("tampered evidence scored")
	}
}
