package specs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpecFilesExist(t *testing.T) {
	required := []string{
		filepath.Join("business-rules", "consolidated.md"),
		filepath.Join("features", "consolidated.md"),
		filepath.Join("technical", "consolidated.md"),
		filepath.Join("agents", "index.md"),
	}

	for _, path := range required {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("required spec file missing: %s", path)
		}
	}
}

func TestPDFIsPhase1ScopeInAuthoritativeSpecs(t *testing.T) {
	features, err := os.ReadFile(filepath.Join("features", "consolidated.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(features), "PDF") {
		t.Error("features/consolidated.md must mention PDF scope")
	}

	business, err := os.ReadFile(filepath.Join("business-rules", "consolidated.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(business), "PDF") {
		t.Error("business-rules/consolidated.md must mention PDF scope")
	}

	tech, err := os.ReadFile(filepath.Join("technical", "consolidated.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tech), "PDF") && !strings.Contains(string(tech), "pdfcpu") {
		t.Error("technical/consolidated.md must reference PDF parsing infrastructure")
	}
}

func TestConflictRuleIsLWWInBusinessRules(t *testing.T) {
	business, err := os.ReadFile(filepath.Join("business-rules", "consolidated.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(business), "last-write-wins") {
		t.Error("business-rules/consolidated.md must specify last-write-wins conflict resolution")
	}
}

func TestSplitSourceOfTruthInTechnicalSpec(t *testing.T) {
	tech, err := os.ReadFile(filepath.Join("technical", "consolidated.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tech), "Markdown") || !strings.Contains(string(tech), "SQLite") {
		t.Error("technical/consolidated.md must define the Markdown/SQLite split source of truth")
	}
}