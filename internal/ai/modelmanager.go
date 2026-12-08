package ai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
)

// ModelManager owns machine-scoped model install, cancel, and removal.
// Pull jobs are independent of workspace import/export operations.
type ModelManager struct {
	logger *slog.Logger
	emit   func(event string, payload map[string]any)

	mu          sync.Mutex
	jobs        map[string]context.CancelFunc
	onInstalled func(model string)
}

// SetOnInstalled registers a callback fired, before the terminal "done" event
// of the model, each time a pull finishes successfully (a chat model pull can
// also finish the embedding model). It must be cheap and non-blocking, and is
// set once at wiring time.
func (m *ModelManager) SetOnInstalled(fn func(model string)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onInstalled = fn
}

func (m *ModelManager) installed(model string) {
	m.mu.Lock()
	fn := m.onInstalled
	m.mu.Unlock()
	if fn != nil {
		fn(model)
	}
}

func NewModelManager(logger *slog.Logger, emit func(event string, payload map[string]any)) *ModelManager {
	if logger == nil {
		logger = slog.Default()
	}
	return &ModelManager{
		logger: logger,
		emit:   emit,
		jobs:   map[string]context.CancelFunc{},
	}
}

func (m *ModelManager) StartPull(runtime *Runtime, id string) (string, error) {
	if m == nil || runtime == nil {
		return "", fmt.Errorf("local AI is not configured")
	}
	if err := ValidateModelID(id); err != nil {
		return "", err
	}
	modelID := strings.TrimSpace(id)

	jobID := newJobID()
	jobCtx, jobCancel := context.WithCancel(context.Background())
	m.mu.Lock()
	m.jobs[jobID] = jobCancel
	m.mu.Unlock()

	go m.runPull(jobCtx, runtime, jobID, modelID)
	return jobID, nil
}

func (m *ModelManager) CancelPull(jobID string) error {
	if m == nil {
		return fmt.Errorf("local AI is not configured")
	}
	m.mu.Lock()
	cancel := m.jobs[strings.TrimSpace(jobID)]
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return nil
}

func (m *ModelManager) Remove(runtime *Runtime, id string) error {
	if m == nil || runtime == nil {
		return fmt.Errorf("local AI is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := runtime.Start(ctx); err != nil {
		m.logger.Warn("ollama runtime start failed")
		return fmt.Errorf("local AI is not ready: could not start Ollama")
	}
	return runtime.NewPuller().RemoveModel(ctx, strings.TrimSpace(id))
}

func (m *ModelManager) CancelAllAndWait() {
	if m == nil {
		return
	}
	m.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(m.jobs))
	for _, cancel := range m.jobs {
		cancels = append(cancels, cancel)
	}
	m.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

func (m *ModelManager) runPull(ctx context.Context, runtime *Runtime, jobID, modelID string) {
	defer m.forget(jobID)
	m.emitEvent("model:pull", map[string]any{
		"model":  modelID,
		"status": "Starting local AI…",
	})
	if err := runtime.StartForPull(ctx, func(p InstallProgress) {
		m.emitEvent("model:pull", map[string]any{
			"model":     modelID,
			"status":    p.Status,
			"completed": p.Completed,
			"total":     p.Total,
		})
	}); err != nil {
		status := "error"
		message := "Could not start the local AI engine."
		if ctx.Err() != nil {
			status = "canceled"
			message = ""
		} else if errors.Is(err, ErrInstallFailed) || errors.Is(err, ErrInstallUnsupported) {
			message = "Could not install the local AI engine. Check the network and try again."
		}
		payload := map[string]any{"model": modelID, "status": status}
		if message != "" {
			payload["message"] = message
		}
		m.emitEvent("model:pull", payload)
		return
	}

	puller := runtime.NewPuller()
	embed := m.embedFollowUp(ctx, puller, modelID)
	if err := puller.PullOne(ctx, modelID, m.progress); err != nil {
		status := "error"
		if ctx.Err() != nil {
			status = "canceled"
		}
		m.emitEvent("model:pull", map[string]any{"model": modelID, "status": status})
		return
	}
	m.installed(modelID)
	done := map[string]any{"model": modelID, "status": "done"}
	if embed != "" {
		// The job goes on with the embedding model; the UI keeps the job.
		done["next"] = embed
	}
	m.emitEvent("model:pull", done)
	if embed != "" {
		m.pullEmbed(ctx, puller, modelID)
	}
}

// embedFollowUp returns EmbedModel when a chat model is pulled and the
// embedding model is missing: without it general chat cannot retrieve notes
// and note indexing waits. It returns "" when the embedding model is the one
// pulled, is installed, or the installed list cannot be read.
func (m *ModelManager) embedFollowUp(ctx context.Context, puller *Puller, modelID string) string {
	if modelID == EmbedModel {
		return ""
	}
	installed, err := puller.ListInstalled(ctx)
	if err != nil {
		m.logger.Warn("model pull could not list installed models", "err", err)
		return ""
	}
	if modelInstalled(installed, EmbedModel) {
		return ""
	}
	return EmbedModel
}

// pullEmbed pulls the embedding model after chatID in the same job. A failure
// leaves chatID installed and is reported on the embedding model.
func (m *ModelManager) pullEmbed(ctx context.Context, puller *Puller, chatID string) {
	err := puller.PullOne(ctx, EmbedModel, m.progress)
	switch {
	case err == nil:
		m.installed(EmbedModel)
		m.emitEvent("model:pull", map[string]any{"model": EmbedModel, "status": "done"})
	case ctx.Err() != nil:
		m.emitEvent("model:pull", map[string]any{"model": EmbedModel, "status": "canceled"})
	default:
		m.logger.Warn("embedding model pull failed after chat model", "model", chatID, "err", err)
		m.emitEvent("model:pull", map[string]any{
			"model":   EmbedModel,
			"status":  "error",
			"message": fmt.Sprintf("%s is installed, but the note indexing model %s could not be downloaded. Download it under Note indexing.", chatID, EmbedModel),
		})
	}
}

func (m *ModelManager) progress(pp PullProgress) {
	m.emitEvent("model:pull", map[string]any{
		"model":     pp.Model,
		"status":    pp.Status,
		"completed": pp.Completed,
		"total":     pp.Total,
	})
}

func (m *ModelManager) forget(jobID string) {
	m.mu.Lock()
	cancel := m.jobs[jobID]
	delete(m.jobs, jobID)
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (m *ModelManager) emitEvent(event string, payload map[string]any) {
	if m.emit == nil {
		return
	}
	m.emit(event, payload)
}

func newJobID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("pull-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}
