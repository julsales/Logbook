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

	mu   sync.Mutex
	jobs map[string]context.CancelFunc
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

	err := runtime.NewPuller().PullOne(ctx, modelID, func(pp PullProgress) {
		m.emitEvent("model:pull", map[string]any{
			"model":     pp.Model,
			"status":    pp.Status,
			"completed": pp.Completed,
			"total":     pp.Total,
		})
	})
	if err != nil {
		status := "error"
		if ctx.Err() != nil {
			status = "canceled"
		}
		m.emitEvent("model:pull", map[string]any{"model": modelID, "status": status})
		return
	}
	m.emitEvent("model:pull", map[string]any{"model": modelID, "status": "done"})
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
