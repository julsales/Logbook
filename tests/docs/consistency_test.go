// Package docs checks that the documentation routers and specs stay consistent.
package docs

import (
	"os"
	"strings"
	"testing"
)

// TestMain runs every check from specs/, so paths below stay relative to it.
func TestMain(m *testing.M) {
	if err := os.Chdir("../../specs"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func readSpec(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func requireContains(t *testing.T, path string, required ...string) {
	t.Helper()
	content := strings.ToLower(readSpec(t, path))
	for _, item := range required {
		if !strings.Contains(content, strings.ToLower(item)) {
			t.Fatalf("%s must contain %q", path, item)
		}
	}
}

func TestDocumentationRoutersPreserveFocusedContext(t *testing.T) {
	requireContains(t, "../AGENTS.md", "CONTEXT.md", "specs/README.md", "docs/agents/issue-tracker.md", "specs/history/")
	requireContains(t, "../docs/README.md", "CONTEXT.md", "specs/README.md", "Matt Pocock", "specs/history/")
	requireContains(t, "README.md",
		"features/notes-and-files.md",
		"features/study.md",
		"features/ai-and-chat.md",
		"technical/storage-filesystem.md",
		"technical/chat-rag.md",
	)
}

func TestContextCapturesDurableUserDecisions(t *testing.T) {
	requireContains(t, "../CONTEXT.md", "durable user decision", "focused spec", "superseded decisions")
}

func TestHistoricalTaskSpecsAreReferenceOnly(t *testing.T) {
	requireContains(t, "history/README.md", "historical reference", "not current source of truth", "do not load")
	for _, path := range []string{
		"history/phase-1/hardening-plan.md",
		"history/phase-3/task-02-ollama-lifecycle.md",
		"history/phase-5/task-04-retrieval.md",
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("historical reference %s must remain available: %v", path, err)
		}
	}
}

func TestRetiredPlanningArtifactsAreNotActiveDocs(t *testing.T) {
	for _, path := range []string{"../PLAN.md", "../wireframe", "agents"} {
		if _, err := os.Stat(path); err == nil {
			t.Fatalf("retired active planning artifact %s must not be present", path)
		} else if !os.IsNotExist(err) {
			t.Fatalf("stat %s: %v", path, err)
		}
	}
}

func TestStorageAuthorityIsSplitBetweenMarkdownAndSQLite(t *testing.T) {
	core := readSpec(t, "business-rules/core.md")
	if strings.Contains(core, "All data stored locally in SQLite") {
		t.Fatal("business rules must not claim note bodies are stored only in SQLite")
	}
	for _, required := range []string{"Markdown files are authoritative", "SQLite is authoritative"} {
		if !strings.Contains(core, required) {
			t.Fatalf("core business rules must declare %q", required)
		}
	}
}
