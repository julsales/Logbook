package ai

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

const (
	DefaultHost        = "127.0.0.1:11434"
	requiredOllamaPort = "11434"
)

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
	if port != requiredOllamaPort {
		return fmt.Errorf("ollama host must use port %s, got %q", requiredOllamaPort, port)
	}
	if hostOnly != "127.0.0.1" && hostOnly != "localhost" {
		return fmt.Errorf("ollama host must be 127.0.0.1, got %q", hostOnly)
	}

	return nil
}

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
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid health check URL: %w", err)
	}
	if parsed.Scheme != "http" {
		return "", fmt.Errorf("health check URL must use http scheme")
	}
	host := parsed.Hostname()
	if host == "0.0.0.0" {
		return "", fmt.Errorf("%w: health check URL %s", ErrWildcardBind, raw)
	}
	if host != "127.0.0.1" && host != "localhost" {
		return "", fmt.Errorf("health check URL must use 127.0.0.1, got %q", host)
	}
	if !strings.HasSuffix(parsed.Path, "/api/tags") {
		return "", fmt.Errorf("health check URL must target /api/tags")
	}
	return parsed.String(), nil
}
