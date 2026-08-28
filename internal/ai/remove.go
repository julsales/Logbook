package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// RemoveModel deletes one allowlisted model from the local Ollama store so the
// user can reclaim disk space without a terminal. A model that is already gone
// is not an error.
func (p *Puller) RemoveModel(ctx context.Context, modelID string) error {
	if err := ValidateModelID(modelID); err != nil {
		if p.logger() != nil {
			p.logger().Warn("model remove rejected", "reason", "unknown model")
		}
		return err
	}

	host := p.Host
	if host == "" {
		host = DefaultHost
	}
	if err := validateHost(host); err != nil {
		if p.logger() != nil {
			p.logger().Warn("model remove rejected", "reason", "invalid host")
		}
		return err
	}

	deleteURL, err := p.resolveDeleteURL(host)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(map[string]any{"model": modelID, "name": modelID})
	if err != nil {
		return fmt.Errorf("encode delete request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, deleteURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build delete request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := p.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("delete model: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))

	switch resp.StatusCode {
	case http.StatusOK, http.StatusNoContent, http.StatusNotFound:
		if p.logger() != nil {
			p.logger().Info("model removed", "model", modelID)
		}
		return nil
	default:
		return fmt.Errorf("delete status %d", resp.StatusCode)
	}
}

func (p *Puller) resolveDeleteURL(host string) (string, error) {
	tagsURL, err := p.resolveTagsURL(host)
	if err != nil {
		return "", err
	}
	deleteURL := strings.Replace(tagsURL, "/api/tags", "/api/delete", 1)
	if deleteURL == tagsURL {
		return "", fmt.Errorf("could not derive delete URL from tags URL")
	}
	return validateDeleteURL(deleteURL)
}
