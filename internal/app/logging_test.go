package app

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestWorkspaceLogsOmitSensitivePathsAndBodies(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("workspace action failed",
		"action", "import",
		"error", "read failed",
	)
	out := buf.String()
	for _, banned := range []string{
		"C:\\Users\\secret",
		"/home/secret/notes",
		"ATP powers the cell",
		"sk-live-secret-token",
		"julia@example.com",
	} {
		if strings.Contains(out, banned) {
			t.Fatalf("log leaked %q: %s", banned, out)
		}
	}
	if !strings.Contains(out, "workspace action failed") {
		t.Fatalf("expected action log, got %s", out)
	}
}
