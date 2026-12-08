package docs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"logbook/internal/adr"
)

const decisionsDir = "../docs/decisions"

var (
	adrFileName   = adr.FileName
	adrStatus     = adr.StatusLine
	adrDate       = adr.DateLine
	adrMarkdownLn = regexp.MustCompile(`\]\(([^)#]+\.md)\)`)
)

type record struct {
	number int
	file   string
	body   string
	status string
}

func readADRs(t *testing.T) []record {
	t.Helper()
	entries, err := os.ReadDir(decisionsDir)
	if err != nil {
		t.Fatalf("read %s: %v", decisionsDir, err)
	}
	var adrs []record
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || name == "README.md" || name == "template.md" {
			continue
		}
		m := adrFileName.FindStringSubmatch(name)
		if m == nil {
			t.Errorf("%s: ADR files are named NNNN-short-title.md", name)
			continue
		}
		var n int
		fmt.Sscanf(m[1], "%d", &n)
		body := readSpec(t, filepath.Join(decisionsDir, name))
		adrs = append(adrs, record{number: n, file: name, body: body})
	}
	return adrs
}

func TestDecisionRecordsHaveRequiredFields(t *testing.T) {
	for _, a := range readADRs(t) {
		if !strings.HasPrefix(a.body, fmt.Sprintf("# %04d. ", a.number)) {
			t.Errorf("%s: first line must be \"# %04d. Title\"", a.file, a.number)
		}
		if !adrStatus.MatchString(a.body) {
			t.Errorf("%s: missing \"- Status:\" (Proposed, Accepted, Deprecated or Superseded by [NNNN](file.md))", a.file)
		}
		if !adrDate.MatchString(a.body) {
			t.Errorf("%s: missing \"- Date: YYYY-MM-DD\"", a.file)
		}
		for _, heading := range []string{"\n## Context\n", "\n## Decision\n"} {
			if !strings.Contains(a.body, heading) {
				t.Errorf("%s: missing %q section", a.file, strings.TrimSpace(heading))
			}
		}
	}
}

// Gaps are allowed: parallel PRs take numbers in any order (ADR 0055). Only a
// number used twice is a problem; fix it with `go run ./cmd/adr renumber FILE`.
func TestDecisionRecordNumbersAreUnique(t *testing.T) {
	seen := map[int]string{}
	for _, a := range readADRs(t) {
		if prev, ok := seen[a.number]; ok {
			t.Errorf("ADR number %04d is used by %s and %s: renumber one of them with `go run ./cmd/adr renumber FILE`", a.number, prev, a.file)
		}
		seen[a.number] = a.file
	}
}

func TestDecisionRecordLinksResolve(t *testing.T) {
	for _, a := range readADRs(t) {
		if m := adrStatus.FindStringSubmatch(a.body); m != nil && m[3] != "" {
			if !strings.HasPrefix(m[3], m[2]+"-") {
				t.Errorf("%s: superseded by %s but links %s", a.file, m[2], m[3])
			}
		}
		for _, m := range adrMarkdownLn.FindAllStringSubmatch(a.body, -1) {
			target := m[1]
			if strings.Contains(target, "://") || strings.Contains(target, "/") {
				continue
			}
			if _, err := os.Stat(filepath.Join(decisionsDir, target)); err != nil {
				t.Errorf("%s: link to missing %s", a.file, target)
			}
		}
	}
}

// The ADR files are the only index, so nothing is listed by hand (ADR 0055).
func TestDecisionIndexIsNotHandMaintained(t *testing.T) {
	adrLink := regexp.MustCompile(`\]\((?:docs/decisions/)?\d{4}-[a-z0-9-]+\.md\)`)
	context := readSpec(t, "../CONTEXT.md")
	if len(adrLink.FindAllString(context, -1)) > 5 {
		t.Error("CONTEXT.md lists decisions by hand: remove them, `go run ./cmd/adr list` prints the index")
	}
	index := readSpec(t, filepath.Join(decisionsDir, "README.md"))
	if strings.Contains(index, "| ADR |") {
		t.Error("docs/decisions/README.md has a hand-written table: remove it, `go run ./cmd/adr list` prints the index")
	}
	requireContains(t, "../CONTEXT.md", "cmd/adr")
}
