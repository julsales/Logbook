package specs

import (
	"os"
	"strings"
	"testing"
)

func readSpec(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func TestPhase1PDFScopeIsConsistent(t *testing.T) {
	files := []string{
		"../PLAN.md",
		"../README.md",
		"agents/index.md",
		"agents/phase-1/AGENTS.md",
	}
	for _, path := range files {
		t.Run(path, func(t *testing.T) {
			content := strings.ToLower(readSpec(t, path))
			if !strings.Contains(content, "pdf import") || !strings.Contains(content, "pdf export") {
				t.Fatalf("%s must include PDF import and PDF export in Phase 1 scope", path)
			}
			for _, contradiction := range []string{"pdf deferral", "pdf import and export are explicitly deferred", "pdf remains unavailable"} {
				if strings.Contains(content, contradiction) {
					t.Fatalf("%s still contains contradictory PDF wording %q", path, contradiction)
				}
			}
		})
	}
}

func TestConflictPolicyIsLWWWithRecoverySnapshot(t *testing.T) {
	plan := strings.ToLower(readSpec(t, "../PLAN.md"))
	for _, required := range []string{"last-write-wins", "recovery snapshot", "user notification"} {
		if !strings.Contains(plan, required) {
			t.Fatalf("PLAN.md must define %q for edit conflicts", required)
		}
	}
	for _, contradiction := range []string{"require an explicit user choice", "do not implement automatic merging or silent last-write-wins", "reject a stale content hash"} {
		if strings.Contains(plan, contradiction) {
			t.Fatalf("PLAN.md still contains contradictory conflict wording %q", contradiction)
		}
	}
}

func TestStorageAuthorityIsSplitBetweenMarkdownAndSQLite(t *testing.T) {
	businessRules := readSpec(t, "business-rules/consolidated.md")
	if strings.Contains(businessRules, "All data stored locally in SQLite") {
		t.Fatal("business rules must not claim note bodies are stored only in SQLite")
	}
	for _, required := range []string{"Markdown files are authoritative", "SQLite is authoritative"} {
		if !strings.Contains(businessRules, required) {
			t.Fatalf("business rules must declare %q", required)
		}
	}
}
