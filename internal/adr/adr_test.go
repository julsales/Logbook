package adr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, name, number, title, status string) {
	t.Helper()
	content := "# " + number + ". " + title + "\n\n- Status: " + status + "\n- Date: 2026-12-06\n\n## Context\n\nc\n\n## Decision\n\n- d\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadReadsTitleAndStatusAndIgnoresIndexAndTemplate(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "0001-first.md", "0001", "First decision", "Accepted")
	write(t, dir, "0003-third.md", "0003", "Third decision", "Superseded by [0004](0004-fourth.md)")
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Decisions"), 0o644)
	os.WriteFile(filepath.Join(dir, "template.md"), []byte("# NNNN. t"), 0o644)

	records, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].Number != 1 || records[1].Number != 3 {
		t.Fatalf("records = %+v", records)
	}
	if records[0].Title != "First decision" || !records[0].InForce() {
		t.Errorf("first = %+v", records[0])
	}
	if records[1].InForce() || records[1].Status != "Superseded" {
		t.Errorf("third = %+v", records[1])
	}
}

func TestNextFreeNumberSkipsGapsAndExtraNumbers(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "0001-a.md", "0001", "A", "Accepted")
	write(t, dir, "0004-d.md", "0004", "D", "Accepted")
	got, err := Next(dir, []int{7, 2})
	if err != nil {
		t.Fatal(err)
	}
	if got != 8 {
		t.Fatalf("Next = %d, want 8", got)
	}
}

func TestNewCopiesTheTemplateWithNumberTitleAndDate(t *testing.T) {
	dir := t.TempDir()
	tpl := "# NNNN. Short title of the decision\n\n- Status: Accepted\n- Date: YYYY-MM-DD\n\n## Context\n\n## Decision\n\n<!-- How to use -->\n"
	os.WriteFile(filepath.Join(dir, "template.md"), []byte(tpl), 0o644)
	name, err := New(dir, "The app Uses SQLite!", "2026-12-06", 12)
	if err != nil {
		t.Fatal(err)
	}
	if name != "0012-the-app-uses-sqlite.md" {
		t.Fatalf("name = %s", name)
	}
	got, _ := os.ReadFile(filepath.Join(dir, name))
	if !strings.HasPrefix(string(got), "# 0012. The app Uses SQLite!\n") || !strings.Contains(string(got), "- Date: 2026-12-06") {
		t.Fatalf("content = %q", got)
	}
	if strings.Contains(string(got), "<!--") {
		t.Error("the how-to comment must not be copied")
	}
	if _, err := New(dir, "The app Uses SQLite!", "2026-12-06", 12); err == nil {
		t.Error("New must not overwrite an existing ADR")
	}
}

func TestRenumberRenamesFixesHeadingAndRewritesLinks(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "docs", "decisions")
	os.MkdirAll(dir, 0o755)
	write(t, dir, "0054-first.md", "0054", "First", "Accepted")
	write(t, dir, "0054-second.md", "0054", "Second", "Accepted")
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("see [0054](docs/decisions/0054-second.md)\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "0054-first.md"), []byte("# 0054. First\n\n- Status: Accepted\n- Date: 2026-12-06\n\nrelates to [0054](0054-second.md)\n"), 0o644)

	if err := Renumber(root, dir, "0054-second.md", 55); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "0054-second.md")); !os.IsNotExist(err) {
		t.Error("old file must be gone")
	}
	moved, _ := os.ReadFile(filepath.Join(dir, "0055-second.md"))
	if !strings.HasPrefix(string(moved), "# 0055. Second\n") {
		t.Errorf("heading = %q", moved)
	}
	agents, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if !strings.Contains(string(agents), "0055-second.md") || strings.Contains(string(agents), "0054-second.md") {
		t.Errorf("AGENTS.md = %q", agents)
	}
	first, _ := os.ReadFile(filepath.Join(dir, "0054-first.md"))
	if !strings.Contains(string(first), "0055-second.md") {
		t.Errorf("link from first = %q", first)
	}
}

func TestRenumberRefusesATakenNumber(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "docs", "decisions")
	os.MkdirAll(dir, 0o755)
	write(t, dir, "0001-a.md", "0001", "A", "Accepted")
	write(t, dir, "0002-b.md", "0002", "B", "Accepted")
	if err := Renumber(root, dir, "0002-b.md", 1); err == nil {
		t.Fatal("expected an error: 0001 is taken")
	}
}
