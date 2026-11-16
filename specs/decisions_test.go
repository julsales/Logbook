package specs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	decisionsDir = "../docs/decisions"
	// contextMaxBytes keeps CONTEXT.md an index: history belongs in ADRs.
	contextMaxBytes = 8000
)

var (
	adrFileName   = regexp.MustCompile(`^(\d{4})-[a-z0-9]+(?:-[a-z0-9]+)*\.md$`)
	adrStatus     = regexp.MustCompile(`(?m)^- Status: (Proposed|Accepted|Deprecated|Superseded by \[(\d{4})\]\(([^)]+)\))$`)
	adrDate       = regexp.MustCompile(`(?m)^- Date: \d{4}-\d{2}-\d{2}$`)
	adrMarkdownLn = regexp.MustCompile(`\]\(([^)#]+\.md)\)`)
)

type adr struct {
	number int
	file   string
	body   string
	status string
}

func readADRs(t *testing.T) []adr {
	t.Helper()
	entries, err := os.ReadDir(decisionsDir)
	if err != nil {
		t.Fatalf("read %s: %v", decisionsDir, err)
	}
	var adrs []adr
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
		adrs = append(adrs, adr{number: n, file: name, body: body})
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

func TestDecisionRecordsAreNumberedWithoutGaps(t *testing.T) {
	adrs := readADRs(t)
	seen := map[int]string{}
	for _, a := range adrs {
		if prev, ok := seen[a.number]; ok {
			t.Errorf("ADR number %04d is used by %s and %s", a.number, prev, a.file)
		}
		seen[a.number] = a.file
	}
	for n := 1; n <= len(adrs); n++ {
		if _, ok := seen[n]; !ok {
			t.Errorf("ADR %04d is missing: numbers must run from 0001 without gaps", n)
		}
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

func TestEveryDecisionIsIndexed(t *testing.T) {
	index := readSpec(t, filepath.Join(decisionsDir, "README.md"))
	context := readSpec(t, "../CONTEXT.md")
	for _, a := range readADRs(t) {
		if !strings.Contains(index, "("+a.file+")") {
			t.Errorf("docs/decisions/README.md does not list %s", a.file)
		}
		accepted := strings.Contains(a.body, "\n- Status: Accepted\n")
		listed := strings.Contains(context, "docs/decisions/"+a.file)
		if accepted && !listed {
			t.Errorf("CONTEXT.md does not list %s, which is in force", a.file)
		}
		if !accepted && listed {
			t.Errorf("CONTEXT.md lists %s, which is not in force", a.file)
		}
	}
}

func TestContextStaysAnIndex(t *testing.T) {
	info, err := os.Stat("../CONTEXT.md")
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() > contextMaxBytes {
		t.Fatalf("CONTEXT.md is %d bytes, over the %d-byte limit: put the decision in a new ADR under docs/decisions/ and keep only a one-line entry in CONTEXT.md", info.Size(), contextMaxBytes)
	}
}
