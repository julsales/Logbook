package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"logbook/internal/platform"
)

// PullProgress describes one ollama pull progress event.
type PullProgress struct {
	Model     string
	Status    string
	Completed int64
	Total     int64
}

// PullFunc pulls one allowlisted model and reports progress.
type PullFunc func(ctx context.Context, modelID string, onProgress func(PullProgress)) error

// Puller downloads allowlisted chat and embed models via ollama pull.
type Puller struct {
	BinPath    string
	Host       string
	HTTPClient *http.Client
	TagsURL    string
	Pull       PullFunc
	Logger     *slog.Logger
}

// PullModels validates chatID, skips models already listed in /api/tags, then pulls
// chatID followed by the embed model.
func (p *Puller) PullModels(ctx context.Context, chatID string, onProgress func(PullProgress)) error {
	if err := ValidateModelID(chatID); err != nil {
		if p.logger() != nil {
			p.logger().Warn("model pull rejected", "reason", "unknown chat model")
		}
		return err
	}

	host := p.Host
	if host == "" {
		host = DefaultHost
	}
	if err := validateHost(host); err != nil {
		if p.logger() != nil {
			p.logger().Warn("model pull rejected", "reason", "invalid host")
		}
		return err
	}

	tagsURL, err := p.resolveTagsURL(host)
	if err != nil {
		return err
	}

	existing, err := p.fetchExistingModels(ctx, tagsURL)
	if err != nil {
		if p.logger() != nil {
			p.logger().Error("model pull tags fetch failed", "err", err)
		}
		return err
	}

	pull := p.Pull
	if pull == nil {
		pull = p.defaultPull
	}

	for _, modelID := range []string{chatID, EmbedModel} {
		if existing.contains(modelID) {
			if p.logger() != nil {
				p.logger().Info("model pull skipped", "model", modelID, "reason", "already present")
			}
			continue
		}
		if p.logger() != nil {
			p.logger().Info("model pull started", "model", modelID)
		}
		if err := pull(ctx, modelID, onProgress); err != nil {
			if p.logger() != nil {
				p.logger().Error("model pull failed", "model", modelID, "err", err)
			}
			return fmt.Errorf("pull %s: %w", modelID, err)
		}
		if p.logger() != nil {
			p.logger().Info("model pull completed", "model", modelID)
		}
	}
	return nil
}

// PullOne pulls a single allowlisted model. Existing tags are skipped.
func (p *Puller) PullOne(ctx context.Context, modelID string, onProgress func(PullProgress)) error {
	if err := ValidateModelID(modelID); err != nil {
		if p.logger() != nil {
			p.logger().Warn("model pull rejected", "reason", "unknown model")
		}
		return err
	}

	host := p.Host
	if host == "" {
		host = DefaultHost
	}
	if err := validateHost(host); err != nil {
		if p.logger() != nil {
			p.logger().Warn("model pull rejected", "reason", "invalid host")
		}
		return err
	}

	tagsURL, err := p.resolveTagsURL(host)
	if err != nil {
		return err
	}

	existing, err := p.fetchExistingModels(ctx, tagsURL)
	if err != nil {
		if p.logger() != nil {
			p.logger().Error("model pull tags fetch failed", "err", err)
		}
		return err
	}

	if existing.contains(modelID) {
		if p.logger() != nil {
			p.logger().Info("model pull skipped", "model", modelID, "reason", "already present")
		}
		return nil
	}

	pull := p.Pull
	if pull == nil {
		pull = p.defaultPull
	}
	if p.logger() != nil {
		p.logger().Info("model pull started", "model", modelID)
	}
	if err := pull(ctx, modelID, onProgress); err != nil {
		if p.logger() != nil {
			p.logger().Error("model pull failed", "model", modelID, "err", err)
		}
		return fmt.Errorf("pull %s: %w", modelID, err)
	}
	if p.logger() != nil {
		p.logger().Info("model pull completed", "model", modelID)
	}
	return nil
}

// ListInstalled returns names from Ollama /api/tags.
func (p *Puller) ListInstalled(ctx context.Context) ([]string, error) {
	host := p.Host
	if host == "" {
		host = DefaultHost
	}
	if err := validateHost(host); err != nil {
		return nil, err
	}
	tagsURL, err := p.resolveTagsURL(host)
	if err != nil {
		return nil, err
	}
	existing, err := p.fetchExistingModels(ctx, tagsURL)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(existing))
	for name := range existing {
		out = append(out, name)
	}
	return out, nil
}

func (p *Puller) logger() *slog.Logger {
	if p.Logger != nil {
		return p.Logger
	}
	return slog.Default()
}

func (p *Puller) resolveTagsURL(host string) (string, error) {
	if p.TagsURL != "" {
		return validateHealthURL(p.TagsURL)
	}
	return healthCheckURL(host, "")
}

type modelSet map[string]struct{}

func (s modelSet) contains(name string) bool {
	if _, ok := s[name]; ok {
		return true
	}
	for installed := range s {
		if installed == name || strings.HasPrefix(installed, name+":") {
			return true
		}
	}
	return false
}

func (p *Puller) fetchExistingModels(ctx context.Context, tagsURL string) (modelSet, error) {
	client := p.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tagsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build tags request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch tags: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: unexpected status %d", ErrNotOllama, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read tags response: %w", err)
	}
	if err := validateOllamaTagsResponse(body); err != nil {
		return nil, err
	}

	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("%w: invalid json response", ErrNotOllama)
	}

	set := make(modelSet, len(payload.Models))
	for _, m := range payload.Models {
		name := strings.TrimSpace(m.Name)
		if name != "" {
			set[name] = struct{}{}
		}
	}
	return set, nil
}

func (p *Puller) resolvePullURL(host string) (string, error) {
	tagsURL, err := p.resolveTagsURL(host)
	if err != nil {
		return "", err
	}
	pullURL := strings.Replace(tagsURL, "/api/tags", "/api/pull", 1)
	if pullURL == tagsURL {
		return "", fmt.Errorf("could not derive pull URL from tags URL")
	}
	return validatePullURL(pullURL)
}

func (p *Puller) defaultPull(ctx context.Context, modelID string, onProgress func(PullProgress)) error {
	if err := ValidateModelID(modelID); err != nil {
		return err
	}
	httpErr := p.httpPull(ctx, modelID, onProgress)
	if httpErr == nil {
		return nil
	}
	if p.BinPath == "" {
		return httpErr
	}
	if err := p.cliPull(ctx, modelID, onProgress); err != nil {
		return fmt.Errorf("%v; cli pull: %w", httpErr, err)
	}
	return nil
}

func (p *Puller) httpPull(ctx context.Context, modelID string, onProgress func(PullProgress)) error {
	host := p.Host
	if host == "" {
		host = DefaultHost
	}
	pullURL, err := p.resolvePullURL(host)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(map[string]any{
		"model":  modelID,
		"name":   modelID,
		"stream": true,
	})
	if err != nil {
		return fmt.Errorf("encode pull request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, pullURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build pull request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := p.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("post pull: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
		return fmt.Errorf("pull status %d", resp.StatusCode)
	}

	dec := json.NewDecoder(resp.Body)
	for {
		var event struct {
			Status    string `json:"status"`
			Error     string `json:"error"`
			Completed int64  `json:"completed"`
			Total     int64  `json:"total"`
		}
		if err := dec.Decode(&event); err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("decode pull stream: %w", err)
		}
		if event.Error != "" {
			return fmt.Errorf("pull: %s", event.Error)
		}
		if onProgress != nil && (event.Status != "" || event.Total > 0) {
			onProgress(PullProgress{
				Model:     modelID,
				Status:    event.Status,
				Completed: event.Completed,
				Total:     event.Total,
			})
		}
	}
}

func (p *Puller) cliPull(ctx context.Context, modelID string, onProgress func(PullProgress)) error {
	if p.BinPath == "" {
		return fmt.Errorf("ollama binary path is required")
	}

	appData, err := platform.AppDataPath()
	if err != nil {
		return fmt.Errorf("%w: app-data unavailable", ErrBinaryRejected)
	}
	resolvedBin, err := validateOllamaBinary(appData, p.BinPath)
	if err != nil {
		return err
	}

	cmd := platform.BackgroundCommandContext(ctx, resolvedBin, "pull", modelID)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start pull: %w", err)
	}

	scanProgress := func(r io.Reader) {
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var event struct {
				Status    string `json:"status"`
				Completed int64  `json:"completed"`
				Total     int64  `json:"total"`
			}
			if err := json.Unmarshal([]byte(line), &event); err != nil {
				continue
			}
			if onProgress == nil {
				continue
			}
			onProgress(PullProgress{
				Model:     modelID,
				Status:    event.Status,
				Completed: event.Completed,
				Total:     event.Total,
			})
		}
	}

	scanProgress(stdout)
	scanProgress(stderr)

	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("pull wait: %w", err)
	}
	return nil
}
