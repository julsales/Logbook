package app

import (
	"bytes"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/workspace"
)

func TestWorkspaceLogsOmitSensitivePathsAndBodies(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	service := workspace.NewService(logger)
	sensitivePath := filepath.Join(t.TempDir(), "julia@example.com", "sk-live-secret-token")
	t.Cleanup(func() { _ = service.Close() })
	sensitiveName := "ATP powers the cell"
	if _, err := service.CreateWorkspace(sensitivePath, sensitiveName); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}

	out := buf.String()
	for _, banned := range []string{
		sensitivePath,
		sensitiveName,
		"sk-live-secret-token",
		"julia@example.com",
	} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}
	if !strings.Contains(out, "workspace action succeeded") {
		t.Fatalf("expected action log, got %s", out)
	}
}
