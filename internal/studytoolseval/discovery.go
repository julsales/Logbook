package studytoolseval

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"logbook/internal/ai"
)

type tagsResponse struct {
	Models []struct {
		Name  string `json:"name"`
		Model string `json:"model"`
	} `json:"models"`
}

func DiscoverModels(ctx context.Context, host string, client *http.Client, hardware ai.Hardware) (Discovery, error) {
	tagsURL, err := tagsEndpoint(host)
	if err != nil {
		return Discovery{}, err
	}
	var cleanup func()
	client, cleanup = safeClient(client)
	defer cleanup()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tagsURL, nil)
	if err != nil {
		return Discovery{}, fmt.Errorf("build model discovery request")
	}
	resp, err := client.Do(req)
	if err != nil {
		return Discovery{}, fmt.Errorf("model discovery request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Discovery{}, fmt.Errorf("model discovery returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Discovery{}, fmt.Errorf("read model discovery response")
	}
	var envelope struct {
		Models json.RawMessage `json:"models"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || len(envelope.Models) == 0 || string(envelope.Models) == "null" {
		return Discovery{}, fmt.Errorf("decode model discovery response")
	}
	var payload tagsResponse
	if err := json.Unmarshal(body, &payload); err != nil || payload.Models == nil {
		return Discovery{}, fmt.Errorf("decode model discovery response")
	}

	allowed := make(map[string]struct{}, len(ai.AllowedChatModels()))
	for _, id := range ai.AllowedChatModels() {
		allowed[id] = struct{}{}
	}
	recommended := ai.Recommend(hardware)
	compatible := make(map[string]struct{}, len(recommended.Compatible))
	for _, id := range recommended.Compatible {
		compatible[id] = struct{}{}
	}
	seen := make(map[string]bool)
	discovery := Discovery{Installed: make([]string, 0), Skipped: make([]SkippedModel, 0)}
	for _, model := range payload.Models {
		name := strings.TrimSpace(model.Name)
		if name == "" {
			name = strings.TrimSpace(model.Model)
		}
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		if name == ai.EmbedModel || strings.Contains(strings.ToLower(name), "embed") {
			discovery.Skipped = append(discovery.Skipped, SkippedModel{Name: name, Reason: "embedding_only"})
			continue
		}
		if _, ok := allowed[name]; !ok {
			discovery.Skipped = append(discovery.Skipped, SkippedModel{Name: name, Reason: "not_allowlisted"})
			continue
		}
		if _, ok := compatible[name]; !ok {
			discovery.Skipped = append(discovery.Skipped, SkippedModel{Name: name, Reason: "hardware_incompatible"})
			continue
		}
		discovery.Installed = append(discovery.Installed, name)
	}
	for _, id := range ai.AllowedChatModels() {
		if !seen[id] {
			discovery.Skipped = append(discovery.Skipped, SkippedModel{Name: id, Reason: "not_installed"})
		}
	}
	sort.Strings(discovery.Installed)
	sort.Slice(discovery.Skipped, func(i, j int) bool { return discovery.Skipped[i].Name < discovery.Skipped[j].Name })
	return discovery, nil
}

func tagsEndpoint(host string) (string, error) {
	if strings.Contains(host, "://") {
		parsed, err := url.Parse(host)
		if err != nil || parsed.Scheme != "http" || parsed.User != nil || parsed.Hostname() != "127.0.0.1" || parsed.Port() == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return "", fmt.Errorf("ollama host must be literal http loopback")
		}
		return "http://127.0.0.1:" + parsed.Port() + "/api/tags", nil
	}
	hostOnly, port, err := net.SplitHostPort(host)
	if err != nil || hostOnly != "127.0.0.1" || port == "" {
		return "", fmt.Errorf("ollama host must be 127.0.0.1:port")
	}
	return "http://127.0.0.1:" + port + "/api/tags", nil
}

func safeClient(client *http.Client) (*http.Client, func()) {
	if client == nil {
		client = http.DefaultClient
	}
	copy := *client
	copy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	cleanup := func() {}
	transport := copy.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	if cloned, ok := transport.(*http.Transport); ok {
		cloned = cloned.Clone()
		cloned.Proxy = nil
		copy.Transport = cloned
		cleanup = cloned.CloseIdleConnections
	}
	return &copy, cleanup
}
