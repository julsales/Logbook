package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// UnloadTimeout bounds the unload requests sent when the app closes.
const UnloadTimeout = 2 * time.Second

// UsedModels records the models this app session sent requests to, so only
// those are unloaded from a system Ollama on close. Safe for concurrent use;
// a nil *UsedModels records nothing.
type UsedModels struct {
	mu  sync.Mutex
	set map[string]struct{}
}

func (u *UsedModels) add(modelID string) {
	if u == nil {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.set == nil {
		u.set = map[string]struct{}{}
	}
	u.set[modelID] = struct{}{}
}

// List returns the used model ids, sorted.
func (u *UsedModels) List() []string {
	if u == nil {
		return nil
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	out := make([]string, 0, len(u.set))
	for id := range u.set {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// OwnsProcess reports whether this app started the Ollama it talks to.
func (r *Runtime) OwnsProcess() bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.process != nil
}

// UnloadUsed asks a system Ollama (one this app reused, not started) to
// unload the models this session used, with keep_alive 0, within
// UnloadTimeout. When the app owns the process, Shutdown stops it instead,
// so nothing is sent. The system Ollama itself keeps running, and models this
// session did not use are left alone. Errors are logged and returned joined.
func (r *Runtime) UnloadUsed(ctx context.Context, used *UsedModels) error {
	models := used.List()
	if r == nil || len(models) == 0 || r.OwnsProcess() {
		return nil
	}
	tagsURL := r.cfg.HealthCheckURL
	var err error
	if tagsURL == "" {
		tagsURL, err = healthCheckURL(r.cfg.Host, "")
	} else {
		tagsURL, err = validateHealthURL(tagsURL)
	}
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, UnloadTimeout)
	defer cancel()
	client := r.cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	errs := make([]error, len(models))
	var wg sync.WaitGroup
	for i, modelID := range models {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = unloadModel(ctx, client, tagsURL, modelID)
			if errs[i] != nil {
				r.logger.Warn("ollama model unload failed", "model", modelID, "err", errs[i])
			}
		}()
	}
	wg.Wait()
	var failed []string
	for i, e := range errs {
		if e != nil {
			failed = append(failed, models[i])
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("unload %s failed", strings.Join(failed, ", "))
	}
	r.logger.Info("ollama models unloaded", "count", len(models))
	return nil
}

// unloadModel sends keep_alive 0 for one model: an empty embed request for
// the embedding model, an empty chat request for chat models.
func unloadModel(ctx context.Context, client *http.Client, tagsURL, modelID string) error {
	if err := ValidateModelID(modelID); err != nil {
		return err
	}
	path := "/api/chat"
	body := map[string]any{"model": modelID, "messages": []any{}, "keep_alive": 0}
	if modelID == EmbedModel {
		path = "/api/embed"
		body = map[string]any{"model": modelID, "input": []string{}, "keep_alive": 0}
	}
	target, err := validateLocalHTTPPath(strings.Replace(tagsURL, "/api/tags", path, 1), path)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
