package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
)

type embedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type embedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
}

// Embed returns vectors for texts using the allowlisted embed model.
func (c *ChatClient) Embed(ctx context.Context, modelID string, texts []string) ([][]float32, error) {
	if err := ValidateModelID(modelID); err != nil {
		if c.logger() != nil {
			c.logger().Warn("embed rejected", "reason", "unknown model")
		}
		return nil, err
	}
	if len(texts) == 0 {
		return nil, nil
	}

	host := c.Host
	if host == "" {
		host = DefaultHost
	}
	if err := validateHost(host); err != nil {
		if c.logger() != nil {
			c.logger().Warn("embed rejected", "reason", "invalid host")
		}
		return nil, err
	}

	url, err := c.resolveEmbedURL(host)
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(embedRequest{Model: modelID, Input: texts})
	if err != nil {
		return nil, fmt.Errorf("marshal embed request: %w", err)
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	c.Used.add(modelID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create embed request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	if c.logger() != nil {
		c.logger().Info("embed started", "model", modelID, "inputs", len(texts))
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		if c.logger() != nil {
			c.logger().Error("embed request failed", "model", modelID, "err", err)
		}
		return nil, fmt.Errorf("embed request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		if c.logger() != nil {
			c.logger().Error("embed read failed", "model", modelID, "status", resp.StatusCode, "err", err)
		}
		return nil, fmt.Errorf("read embed response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		if c.logger() != nil {
			c.logger().Error("embed failed", "model", modelID, "status", resp.StatusCode)
		}
		return nil, fmt.Errorf("embed status %d", resp.StatusCode)
	}

	var parsed embedResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		if c.logger() != nil {
			c.logger().Error("embed decode failed", "model", modelID, "status", resp.StatusCode, "err", err)
		}
		return nil, fmt.Errorf("decode embed response: %w", err)
	}
	if len(parsed.Embeddings) != len(texts) {
		if c.logger() != nil {
			c.logger().Error("embed count mismatch", "model", modelID, "status", resp.StatusCode)
		}
		return nil, fmt.Errorf("embedder returned %d vectors, want %d", len(parsed.Embeddings), len(texts))
	}

	if c.logger() != nil {
		c.logger().Info("embed finished", "model", modelID, "status", resp.StatusCode, "inputs", len(texts))
	}
	return parsed.Embeddings, nil
}

func (c *ChatClient) resolveEmbedURL(host string) (string, error) {
	if c.EmbedURL != "" {
		return c.EmbedURL, nil
	}
	_, port, err := net.SplitHostPort(host)
	if err != nil {
		return "", fmt.Errorf("invalid ollama host %q: %w", host, err)
	}
	return fmt.Sprintf("http://127.0.0.1:%s/api/embed", port), nil
}
