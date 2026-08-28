package ai

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

const DefaultHost = "127.0.0.1:11434"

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
	if hostOnly != "127.0.0.1" && hostOnly != "localhost" {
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
	if host != "127.0.0.1" && host != "localhost" {
		return "", fmt.Errorf("ollama URL must use 127.0.0.1, got %q", host)
	}
	if !strings.HasSuffix(parsed.Path, wantSuffix) {
		return "", fmt.Errorf("ollama URL must target %s", wantSuffix)
	}
	return parsed.String(), nil
}
