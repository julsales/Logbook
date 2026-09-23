package ai

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateHostRejectsLocalhost(t *testing.T) {
	if err := validateHost("127.0.0.1:11434"); err != nil {
		t.Fatalf("validateHost(127.0.0.1) error = %v", err)
	}
	err := validateHost("localhost:11434")
	if err == nil {
		t.Fatal("validateHost(localhost) error = nil, want loopback-only rejection")
	}
	if errors.Is(err, ErrWildcardBind) {
		t.Fatalf("validateHost(localhost) = %v, want host rejection not wildcard", err)
	}
}

func TestValidateLocalHTTPPathRejectsLocalhost(t *testing.T) {
	if _, err := validateLocalHTTPPath("http://127.0.0.1:11434/api/tags", "/api/tags"); err != nil {
		t.Fatalf("validateLocalHTTPPath(127.0.0.1) error = %v", err)
	}
	_, err := validateLocalHTTPPath("http://localhost:11434/api/tags", "/api/tags")
	if err == nil {
		t.Fatal("validateLocalHTTPPath(localhost) error = nil, want loopback-only rejection")
	}
	if !strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("validateLocalHTTPPath(localhost) error = %v, want 127.0.0.1 requirement", err)
	}
}
