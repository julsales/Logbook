package ai

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

const DefaultHost = "127.0.0.1:11434"

func validateCompletionsURL(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid completions URL: %w", err)
	}
	if parsed.Scheme != "http" {
		return "", fmt.Errorf("completions URL must use http scheme")
	}
	if parsed.User != nil {
		return "", fmt.Errorf("completions URL must not include user information")
	}
	if parsed.Hostname() != "127.0.0.1" {
		return "", fmt.Errorf("completions URL must use 127.0.0.1, got %q", parsed.Hostname())
	}
	if parsed.Port() == "" {
		return "", fmt.Errorf("completions URL must include a port")
	}
	if parsed.Path != "/v1/chat/completions" || parsed.RawPath != "" {
		return "", fmt.Errorf("completions URL must target /v1/chat/completions")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("completions URL must not include query or fragment")
	}
	return parsed.String(), nil
}

func completionsHealthURL(completionsURL string) (string, error) {
	parsed, err := url.Parse(completionsURL)
	if err != nil {
		return "", fmt.Errorf("invalid completions URL: %w", err)
	}
	parsed.Path = "/api/tags"
	parsed.RawPath = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return validateHealthURL(parsed.String())
}

func validateHost(host string) error {
	if strings.Contains(host, "0.0.0.0") {
		return fmt.Errorf("%w: %s", ErrWildcardBind, host)
	}

	hostOnly, port, err := net.SplitHostPort(host)
	if err != nil {
		return fmt.Errorf("invalid ollama host %q: %w", host, err)
	}
	if port == "" {
		return fmt.Errorf("invalid ollama host %q: missing port", host)
	}
	if hostOnly != "127.0.0.1" {
		return fmt.Errorf("ollama host must be 127.0.0.1, got %q", hostOnly)
	}

	return nil
}

func healthCheckURL(host string, override string) (string, error) {
	if override != "" {
		return validateHealthURL(override)
	}
	if err := validateHost(host); err != nil {
		return "", err
	}
	_, port, err := net.SplitHostPort(host)
	if err != nil {
		return "", fmt.Errorf("invalid ollama host %q: %w", host, err)
	}
	return validateHealthURL(fmt.Sprintf("http://127.0.0.1:%s/api/tags", port))
}

func validateHealthURL(raw string) (string, error) {
	return validateLocalHTTPPath(raw, "/api/tags")
}

func validatePullURL(raw string) (string, error) {
	return validateLocalHTTPPath(raw, "/api/pull")
}

func validateDeleteURL(raw string) (string, error) {
	return validateLocalHTTPPath(raw, "/api/delete")
}

func validateLocalHTTPPath(raw, wantSuffix string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid ollama URL: %w", err)
	}
	if parsed.Scheme != "http" {
		return "", fmt.Errorf("ollama URL must use http scheme")
	}
	host := parsed.Hostname()
	if host == "0.0.0.0" {
		return "", fmt.Errorf("%w: ollama URL %s", ErrWildcardBind, raw)
	}
	if host != "127.0.0.1" {
		return "", fmt.Errorf("ollama URL must use 127.0.0.1, got %q", host)
	}
	if !strings.HasSuffix(parsed.Path, wantSuffix) {
		return "", fmt.Errorf("ollama URL must target %s", wantSuffix)
	}
	return parsed.String(), nil
}
