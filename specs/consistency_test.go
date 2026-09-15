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

func TestCanonicalDocsPointToDurableSources(t *testing.T) {
	canonicalSpecs := []string{
		"specs/business-rules/consolidated.md",
		"specs/features/consolidated.md",
		"specs/technical/consolidated.md",
	}

	for _, path := range []string{"../AGENTS.md", "../docs/README.md"} {
		t.Run(path, func(t *testing.T) {
			content := readSpec(t, path)
			for _, required := range canonicalSpecs {
				if !strings.Contains(content, required) {
					t.Fatalf("%s must point to canonical spec %q", path, required)
				}
			}
		})
	}

	readme := readSpec(t, "../README.md")
	for _, required := range []string{"AGENTS.md", "docs/README.md", "specs/", "DESIGN.md"} {
		if !strings.Contains(readme, required) {
			t.Fatalf("README.md must point to documentation entry %q", required)
		}
	}
}

func TestRetiredPlanningArtifactsAreNotActiveDocs(t *testing.T) {
	for _, path := range []string{"../PLAN.md", "../wireframe", "agents"} {
		if _, err := os.Stat(path); err == nil {
			t.Fatalf("retired planning artifact %s must not be present in the active documentation tree", path)
		} else if !os.IsNotExist(err) {
			t.Fatalf("stat %s: %v", path, err)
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
