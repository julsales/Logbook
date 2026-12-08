package ai

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// fakeOllama serves /api/tags and /api/pull. failPull makes one model's pull
// fail; block makes one model's pull wait until the request is canceled.
type fakeOllama struct {
	mu        sync.Mutex
	installed []string
	pulled    []string
	failPull  string
	block     string
	blocked   chan struct{}
}

func (f *fakeOllama) handler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/tags":
		f.mu.Lock()
		models := make([]map[string]string, 0, len(f.installed))
		for _, name := range f.installed {
			models = append(models, map[string]string{"name": name})
		}
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"models": models})
	case r.Method == http.MethodPost && r.URL.Path == "/api/pull":
		var body struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.pulled = append(f.pulled, body.Model)
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/x-ndjson")
		if body.Model == f.block {
			_, _ = w.Write([]byte("{\"status\":\"pulling\",\"completed\":1,\"total\":10}\n"))
			w.(http.Flusher).Flush()
			close(f.blocked)
			<-r.Context().Done()
			return
		}
		if body.Model == f.failPull {
			_, _ = w.Write([]byte("{\"error\":\"registry unreachable\"}\n"))
			return
		}
		_, _ = w.Write([]byte("{\"status\":\"pulling\",\"completed\":10,\"total\":10}\n{\"status\":\"success\"}\n"))
		f.mu.Lock()
		f.installed = append(f.installed, body.Model+":latest")
		f.mu.Unlock()
	default:
		http.NotFound(w, r)
	}
}

func (f *fakeOllama) pulls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.pulled...)
}

type pullRecorder struct {
	mu     sync.Mutex
	events []map[string]any
	ended  chan struct{}
	last   string
}

// record closes ended on the job's last event: a terminal status without a
// follow-up model.
func (r *pullRecorder) record(event string, payload map[string]any) {
	if event != "model:pull" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, payload)
	status, _ := payload["status"].(string)
	_, next := payload["next"]
	if (status == "done" || status == "error" || status == "canceled") && !next && r.last == "" {
		r.last = status
		close(r.ended)
	}
}

func (r *pullRecorder) snapshot() []map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]map[string]any(nil), r.events...)
}

func startFakePull(t *testing.T, fake *fakeOllama, model string) (*ModelManager, *pullRecorder, string) {
	t.Helper()
	mgr, rec, rt := newFakePullManager(t, fake)
	job, err := mgr.StartPull(rt, model)
	if err != nil {
		t.Fatalf("StartPull(%q) error = %v", model, err)
	}
	return mgr, rec, job
}

func newFakePullManager(t *testing.T, fake *fakeOllama) (*ModelManager, *pullRecorder, *Runtime) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(fake.handler))
	t.Cleanup(srv.Close)
	rec := &pullRecorder{ended: make(chan struct{})}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	mgr := NewModelManager(logger, rec.record)
	rt := NewRuntime(RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		Serve: func(context.Context, *Runtime) (ProcessHandle, error) {
			return &noopProcessHandle{}, nil
		},
	}, logger)
	return mgr, rec, rt
}

func waitEnded(t *testing.T, rec *pullRecorder) {
	t.Helper()
	select {
	case <-rec.ended:
	case <-time.After(5 * time.Second):
		t.Fatalf("pull job did not end; events = %v", rec.snapshot())
	}
}

func terminal(events []map[string]any, model string) map[string]any {
	for _, payload := range events {
		status := payload["status"]
		if payload["model"] == model && (status == "done" || status == "error" || status == "canceled") {
			return payload
		}
	}
	return nil
}

func TestStartPull_chatModelAlsoPullsMissingEmbedModel(t *testing.T) {
	fake := &fakeOllama{}
	_, rec, _ := startFakePull(t, fake, "qwen3:4b")
	waitEnded(t, rec)

	if got := fake.pulls(); len(got) != 2 || got[0] != "qwen3:4b" || got[1] != EmbedModel {
		t.Fatalf("pulls = %v, want the chat model then %s", got, EmbedModel)
	}
	events := rec.snapshot()
	if chat := terminal(events, "qwen3:4b"); chat == nil || chat["status"] != "done" || chat["next"] != EmbedModel {
		t.Fatalf("chat terminal event = %v, want done with next %s", chat, EmbedModel)
	}
	if embed := terminal(events, EmbedModel); embed == nil || embed["status"] != "done" {
		t.Fatalf("embed terminal event = %v, want done", embed)
	}
	sawEmbedProgress := false
	for _, payload := range events {
		if payload["model"] == EmbedModel && payload["status"] == "pulling" {
			sawEmbedProgress = true
		}
	}
	if !sawEmbedProgress {
		t.Fatalf("no progress named the embed model: %v", events)
	}
}

func TestStartPull_skipsEmbedModelWhenInstalled(t *testing.T) {
	fake := &fakeOllama{installed: []string{EmbedModel + ":latest"}}
	_, rec, _ := startFakePull(t, fake, "qwen3:4b")
	waitEnded(t, rec)

	if got := fake.pulls(); len(got) != 1 || got[0] != "qwen3:4b" {
		t.Fatalf("pulls = %v, want only the chat model", got)
	}
	if chat := terminal(rec.snapshot(), "qwen3:4b"); chat == nil || chat["status"] != "done" || chat["next"] != nil {
		t.Fatalf("chat terminal event = %v, want done without next", chat)
	}
}

func TestStartPull_embedModelAlonePullsOnce(t *testing.T) {
	fake := &fakeOllama{}
	_, rec, _ := startFakePull(t, fake, EmbedModel)
	waitEnded(t, rec)

	if got := fake.pulls(); len(got) != 1 || got[0] != EmbedModel {
		t.Fatalf("pulls = %v, want %s once", got, EmbedModel)
	}
}

func TestStartPull_cancelStopsTheChatPullAndTheEmbedPull(t *testing.T) {
	fake := &fakeOllama{block: "qwen3:4b", blocked: make(chan struct{})}
	mgr, rec, job := startFakePull(t, fake, "qwen3:4b")
	select {
	case <-fake.blocked:
	case <-time.After(5 * time.Second):
		t.Fatal("chat pull never started")
	}
	if err := mgr.CancelPull(job); err != nil {
		t.Fatalf("CancelPull() error = %v", err)
	}
	waitEnded(t, rec)

	if got := fake.pulls(); len(got) != 1 {
		t.Fatalf("pulls = %v, want the embed model never pulled after cancel", got)
	}
	if chat := terminal(rec.snapshot(), "qwen3:4b"); chat == nil || chat["status"] != "canceled" {
		t.Fatalf("chat terminal event = %v, want canceled", chat)
	}
}

func TestStartPull_cancelDuringEmbedPullKeepsTheChatModel(t *testing.T) {
	fake := &fakeOllama{block: EmbedModel, blocked: make(chan struct{})}
	mgr, rec, job := startFakePull(t, fake, "qwen3:4b")
	select {
	case <-fake.blocked:
	case <-time.After(5 * time.Second):
		t.Fatal("embed pull never started")
	}
	if err := mgr.CancelPull(job); err != nil {
		t.Fatalf("CancelPull() error = %v", err)
	}
	waitEnded(t, rec)

	events := rec.snapshot()
	if chat := terminal(events, "qwen3:4b"); chat == nil || chat["status"] != "done" {
		t.Fatalf("chat terminal event = %v, want done", chat)
	}
	if embed := terminal(events, EmbedModel); embed == nil || embed["status"] != "canceled" {
		t.Fatalf("embed terminal event = %v, want canceled", embed)
	}
}

func TestStartPull_embedFailureKeepsChatSuccessAndReportsTheError(t *testing.T) {
	fake := &fakeOllama{failPull: EmbedModel}
	_, rec, _ := startFakePull(t, fake, "qwen3:4b")
	waitEnded(t, rec)

	events := rec.snapshot()
	if chat := terminal(events, "qwen3:4b"); chat == nil || chat["status"] != "done" {
		t.Fatalf("chat terminal event = %v, want done", chat)
	}
	embed := terminal(events, EmbedModel)
	if embed == nil || embed["status"] != "error" {
		t.Fatalf("embed terminal event = %v, want error", embed)
	}
	if message, _ := embed["message"].(string); message == "" {
		t.Fatalf("embed error has no message: %v", embed)
	}
	for _, payload := range events {
		if payload["model"] == "qwen3:4b" && payload["status"] == "error" {
			t.Fatalf("chat download reported as failed: %v", payload)
		}
	}
}

func TestStartPull_reportsEachInstalledModel(t *testing.T) {
	fake := &fakeOllama{}
	mgr, rec, rt := newFakePullManager(t, fake)
	var mu sync.Mutex
	var installed []string
	mgr.SetOnInstalled(func(model string) {
		mu.Lock()
		defer mu.Unlock()
		installed = append(installed, model)
	})
	if _, err := mgr.StartPull(rt, "qwen3:4b"); err != nil {
		t.Fatalf("StartPull() error = %v", err)
	}
	waitEnded(t, rec)

	mu.Lock()
	defer mu.Unlock()
	if len(installed) != 2 || installed[0] != "qwen3:4b" || installed[1] != EmbedModel {
		t.Fatalf("installed = %v, want the chat model then %s", installed, EmbedModel)
	}
}

func TestStartPull_doesNotReportAFailedOrCanceledPull(t *testing.T) {
	fake := &fakeOllama{failPull: EmbedModel}
	mgr, rec, rt := newFakePullManager(t, fake)
	var mu sync.Mutex
	var installed []string
	mgr.SetOnInstalled(func(model string) {
		mu.Lock()
		defer mu.Unlock()
		installed = append(installed, model)
	})
	if _, err := mgr.StartPull(rt, EmbedModel); err != nil {
		t.Fatalf("StartPull() error = %v", err)
	}
	waitEnded(t, rec)

	mu.Lock()
	defer mu.Unlock()
	if len(installed) != 0 {
		t.Fatalf("installed = %v, want none after a failed pull", installed)
	}
}
