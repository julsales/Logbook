package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/rageval"
)

// derivedQueryServer answers embeddings and structured query generation, and
// fails the test on any other model call.
func derivedQueryServer(t *testing.T, generations *int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		case "/api/chat":
			var request struct {
				Format struct {
					Required []string `json:"required"`
				} `json:"format"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil || len(request.Format.Required) != 1 {
				t.Errorf("only structured query generation is expected: %v", err)
				return
			}
			*generations++
			content, _ := json.Marshal(map[string]string{request.Format.Required[0]: fmt.Sprintf("assunto inventado número %d", *generations)})
			_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": string(content)}, "done": true})
		default:
			t.Errorf("unexpected model path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
}

// importENEMFixture embeds ten questions of each ENEM area.
func importENEMFixture(t *testing.T, dir, wsPath string) {
	t.Helper()
	ws, err := openExperimentWorkspace(wsPath)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	// Question numbers inside each area of the ENEM layout.
	for _, first := range []int{1, 46, 91, 136} {
		for i := 0; i < 10; i++ {
			lines = append(lines, fmt.Sprintf(`{"id":"questao_%d","question":"Enunciado %d.","alternatives":["a","b","c","d","e"],"label":"A"}`, first+i, first+i))
		}
	}
	questionFile := filepath.Join(dir, "2023.jsonl")
	if err := os.WriteFile(questionFile, []byte(strings.Join(lines, "\n")), 0o600); err != nil {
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
}

func TestDerivedQueriesFeedARetrievalOnlyRun(t *testing.T) {
	generations := 0
	server := derivedQueryServer(t, &generations)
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
	for i := 0; i < 20; i++ {
		body := fmt.Sprintf("# Nota %d\n\nParágrafo %d sobre energia: %s", i, i, strings.Repeat("a célula usa ATP para realizar trabalho. ", 4))
		if err := os.WriteFile(filepath.Join(docs, fmt.Sprintf("nota-%02d.md", i)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var stdout bytes.Buffer
	if err := run([]string{"rag-index", "-workspace", wsPath, "-dir", docs}, &stdout); err != nil {
		t.Fatal(err)
	}
	importENEMFixture(t, dir, wsPath)

	queries := filepath.Join(dir, "queries")
	if err := run([]string{"rag-queries", "-workspace", wsPath, "-out", queries}, &stdout); err != nil {
		t.Fatal(err)
	}
	enemPath, chatPath := filepath.Join(queries, "enem-queries.jsonl"), filepath.Join(queries, "chat-queries.jsonl")
	enemCases, err := readEvalJSONL[rageval.Case](enemPath)
	if err != nil {
		t.Fatal(err)
	}
	chatCases, err := readEvalJSONL[rageval.Case](chatPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(enemCases) != 40 || len(chatCases) != 20 || generations != 60 {
		t.Fatalf("enem=%d chat=%d generations=%d", len(enemCases), len(chatCases), generations)
	}
	perArea, sources := map[string]int{}, map[string]bool{}
	for _, c := range append(append([]rageval.Case{}, enemCases...), chatCases...) {
		if c.RelevanceBasis != rageval.DerivedFromSource || c.DataKind != "synthetic" || c.Reviewed || c.JudgedBy != "" || c.QueryModel == "" || len(c.Relevant) != 1 || sources[c.Relevant[0]] {
			t.Fatalf("not an honest derived case: %+v", c)
		}
		sources[c.Relevant[0]] = true
		perArea[strings.SplitN(c.ID, "-", 2)[0]]++
	}
	for _, area := range []string{"linguagens", "humanas", "natureza", "matematica"} {
		if perArea[area] != 10 {
			t.Fatalf("%s=%d, want 10", area, perArea[area])
		}
	}

	// Adding the notes later must not rewrite the ENEM set already measured.
	later := filepath.Join(dir, "chat-later")
	if err := run([]string{"rag-queries", "-workspace", wsPath, "-chat-only", "-out", later}, &stdout); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(later)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "chat-queries.jsonl" || generations != 80 {
		t.Fatalf("chat-only wrote %v after %d generations", entries, generations)
	}
	if err := run([]string{"rag-queries", "-workspace", wsPath, "-chat-only", "-enem-only", "-out", filepath.Join(dir, "neither")}, &stdout); err == nil {
		t.Fatal("asked for neither set")
	}

	result := filepath.Join(dir, "run")
	if err := run([]string{"rag-eval", "-workspace", wsPath, "-enem-queries", enemPath, "-chat-queries", chatPath, "-revision", "synthetic-fixture", "-corpus-kind", "synthetic", "-retrieval-only", "-out", result}, &stdout); err != nil {
		t.Fatal(err)
	}
	if generations != 80 {
		t.Fatal("a retrieval-only run generated answers")
	}
	var evidence ragEvalRun
	if err := readEvalJSON(filepath.Join(result, "run.json"), &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.Answers == nil || len(evidence.Answers) != 0 || evidence.ChatModel != "" || evidence.CitationProtocol != "" ||
		evidence.ENEM.Derived != 40 || evidence.Chat.Derived != 20 || evidence.ID != evidence.fingerprint() {
		t.Fatalf("unexpected retrieval-only run: %+v", evidence)
	}
	entries, err = os.ReadDir(result)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("retrieval-only run wrote judgment sheets: %v", entries)
	}
}

// Without a notes folder there is no chat corpus yet; ENEM retrieval can
// still be measured on its own.
func TestENEMOnlyNeedsNoChatCorpus(t *testing.T) {
	generations := 0
	server := derivedQueryServer(t, &generations)
	defer server.Close()
	previous := newRAGEvalClient
	newRAGEvalClient = func() *ai.ChatClient {
		return &ai.ChatClient{Host: strings.TrimPrefix(server.URL, "http://"), HTTPClient: server.Client()}
	}
	defer func() { newRAGEvalClient = previous }()
	dir := t.TempDir()
	wsPath := filepath.Join(dir, "experiment.sqlite3")
	importENEMFixture(t, dir, wsPath)

	var stdout bytes.Buffer
	if err := run([]string{"rag-queries", "-workspace", wsPath, "-out", filepath.Join(dir, "both")}, &stdout); err == nil {
		t.Fatal("chat queries written without a chat corpus")
	}
	queries := filepath.Join(dir, "queries")
	if err := run([]string{"rag-queries", "-workspace", wsPath, "-enem-only", "-out", queries}, &stdout); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(queries, "chat-queries.jsonl")); !os.IsNotExist(err) {
		t.Fatal("ENEM-only wrote a chat query set")
	}
	eval := []string{"rag-eval", "-workspace", wsPath, "-enem-queries", filepath.Join(queries, "enem-queries.jsonl"), "-revision", "synthetic-fixture", "-corpus-kind", "synthetic", "-enem-only"}
	if err := run(append(append([]string{}, eval...), "-out", filepath.Join(dir, "answers")), &stdout); err == nil {
		t.Fatal("ENEM-only run must be retrieval only: answers need the chat corpus")
	}
	result := filepath.Join(dir, "run")
	if err := run(append(append([]string{}, eval...), "-retrieval-only", "-out", result), &stdout); err != nil {
		t.Fatal(err)
	}
	var evidence ragEvalRun
	if err := readEvalJSON(filepath.Join(result, "run.json"), &evidence); err != nil {
		t.Fatal(err)
	}
	_, chatCorpus := evidence.Corpora["chat"]
	if evidence.ENEM.Queries != 40 || evidence.Chat.Queries != 0 || chatCorpus || evidence.ID != evidence.fingerprint() {
		t.Fatalf("unexpected ENEM-only run: %+v", evidence)
	}
}
