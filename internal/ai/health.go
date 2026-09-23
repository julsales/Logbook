package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultHealthPollInterval  = 50 * time.Millisecond
	defaultHealthTimeout       = 30 * time.Second
	existingOllamaProbeTimeout = 400 * time.Millisecond
)

func validateOllamaTagsResponse(body []byte) error {
	var payload struct {
		Models json.RawMessage `json:"models"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return fmt.Errorf("%w: invalid json response", ErrNotOllama)
	}
	if payload.Models == nil {
		return fmt.Errorf("%w: missing models array", ErrNotOllama)
	}
	var models []json.RawMessage
	if err := json.Unmarshal(payload.Models, &models); err != nil {
		return fmt.Errorf("%w: models field is not an array", ErrNotOllama)
	}
	if models == nil {
		return fmt.Errorf("%w: models field is not an array", ErrNotOllama)
	}
	return nil
}

func checkOllamaHealth(ctx context.Context, client *http.Client, healthURL string) error {
	if client == nil {
		client = http.DefaultClient
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		return fmt.Errorf("build health check request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read health check response: %w", err)
	}
	return validateOllamaTagsResponse(body)
}

// probeExistingOllama does a single short health check so Start can reuse a
// user-installed ollama serve without waiting the full health timeout.
func probeExistingOllama(ctx context.Context, client *http.Client, healthURL string) bool {
	probeCtx, cancel := context.WithTimeout(ctx, existingOllamaProbeTimeout)
	defer cancel()
	return checkOllamaHealth(probeCtx, client, healthURL) == nil
}

func waitForOllamaHealth(ctx context.Context, client *http.Client, healthURL string, pollInterval, timeout time.Duration) error {
	if pollInterval <= 0 {
		pollInterval = defaultHealthPollInterval
	}
	if timeout <= 0 {
		timeout = defaultHealthTimeout
	}

	deadline, ok := ctx.Deadline()
	if !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
		deadline, _ = ctx.Deadline()
	} else if time.Until(deadline) > timeout {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	var lastErr error
	for {
		lastErr = checkOllamaHealth(ctx, client, healthURL)
		if lastErr == nil {
			return nil
		}
		if errors.Is(lastErr, ErrNotOllama) {
			return lastErr
		}

		select {
		case <-ctx.Done():
			if lastErr != nil {
				return fmt.Errorf("%w: health check failed: %w", ErrNotReady, lastErr)
			}
			return fmt.Errorf("%w: %w", ErrNotReady, ctx.Err())
		case <-ticker.C:
		}
	}
}
