package specs

import (
	"os"
	"strings"
	"testing"
)

func readSpec(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read spec %s: %v", path, err)
	}
	return string(data)
}

func TestPDFImportIsPhase1Scope(t *testing.T) {
	t.Run("business rules say PDF import is free tier", func(t *testing.T) {
		content := readSpec(t, "business-rules/consolidated.md")
		if !strings.Contains(content, "PDF import") {
			t.Fatal("business-rules/consolidated.md does not mention PDF import")
		}
		if strings.Contains(strings.ToLower(content), "pdf import is deferred") {
			t.Fatal("business-rules/consolidated.md incorrectly defers PDF import")
		}
	})

	t.Run("features list PDF import as MVP", func(t *testing.T) {
		content := readSpec(t, "features/consolidated.md")
		if !strings.Contains(content, "Import PDFs") {
			t.Fatal("features/consolidated.md does not list Import PDFs in MVP")
		}
	})

	t.Run("phase 1 agent scope includes PDF import", func(t *testing.T) {
		content := readSpec(t, "agents/phase-1/AGENTS.md")
		if !strings.Contains(content, "PDF import") {
			t.Fatal("phase-1/AGENTS.md does not include PDF import in scope")
		}
	})

	t.Run("plan decisions reflect PDF as Phase 1 scope", func(t *testing.T) {
		content := readSpec(t, "../PLAN.md")
		if !strings.Contains(content, "PDF import and PDF export are Phase 1 scope") {
			t.Fatal("PLAN.md does not state PDF is Phase 1 scope")
		}
	})

	t.Run("readme reflects PDF as Phase 1 scope", func(t *testing.T) {
		content := readSpec(t, "../README.md")
		if !strings.Contains(content, "PDF:") || strings.Contains(strings.ToLower(content), "pdf: import is deferred") {
			t.Fatal("README.md does not state PDF is Phase 1 scope")
		}
	})
}

func TestLWWConflictRuleIsDeclared(t *testing.T) {
	t.Run("plan decisions declare LWW conflict rule", func(t *testing.T) {
		content := readSpec(t, "../PLAN.md")
		if !strings.Contains(content, "last-write-wins") {
			t.Fatal("PLAN.md does not declare last-write-wins conflict rule")
		}
	})
}

func TestMarkdownSQLiteSplitAuthorityIsDeclared(t *testing.T) {
	t.Run("plan decisions declare Markdown/SQLite split", func(t *testing.T) {
		content := readSpec(t, "../PLAN.md")
		if !strings.Contains(content, "Markdown files are authoritative for note body content") {
			t.Fatal("PLAN.md does not declare Markdown/SQLite split authority")
		}
	})

	t.Run("technical spec declares Markdown/SQLite split", func(t *testing.T) {
		content := readSpec(t, "technical/consolidated.md")
		if !strings.Contains(content, "Markdown files are authoritative") || !strings.Contains(content, "SQLite is authoritative") {
			t.Fatal("technical/consolidated.md does not declare Markdown/SQLite split authority")
		}
	})
}
