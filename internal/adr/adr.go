// Package adr reads the decision records in docs/decisions and helps create
// and renumber them. The ADR files are the only source of truth: there is no
// hand-written index to keep in step with them (ADR 0055).
package adr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	// FileName matches NNNN-short-title.md.
	FileName = regexp.MustCompile(`^(\d{4})-[a-z0-9]+(?:-[a-z0-9]+)*\.md$`)
	// StatusLine matches the "- Status:" line and captures the status word.
	StatusLine = regexp.MustCompile(`(?m)^- Status: (Proposed|Accepted|Deprecated|Superseded by \[(\d{4})\]\(([^)]+)\))$`)
	// DateLine matches the "- Date:" line.
	DateLine = regexp.MustCompile(`(?m)^- Date: \d{4}-\d{2}-\d{2}$`)

	dateValue = regexp.MustCompile(`(?m)^- Date: (\S+)$`)
	heading   = regexp.MustCompile(`^# (\d{4})\. (.+)$`)
	nonSlug   = regexp.MustCompile(`[^a-z0-9]+`)
	howToNote = regexp.MustCompile(`(?s)\n*<!--.*?-->\n*`)
)

// Record is one decision record.
type Record struct {
	Number int
	File   string
	Title  string
	Status string // Proposed, Accepted, Deprecated or Superseded
	Date   string
}

// InForce reports whether the decision is currently in force.
func (r Record) InForce() bool { return r.Status == "Accepted" }

// Load reads every well-named ADR in dir, ordered by number then file name.
// README.md, template.md and files that do not follow the naming rule are skipped;
// tests/docs reports those.
func Load(dir string) ([]Record, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var records []Record
	for _, e := range entries {
		m := FileName.FindStringSubmatch(e.Name())
		if e.IsDir() || m == nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		number, _ := strconv.Atoi(m[1])
		records = append(records, parse(number, e.Name(), string(raw)))
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].Number != records[j].Number {
			return records[i].Number < records[j].Number
		}
		return records[i].File < records[j].File
	})
	return records, nil
}

func parse(number int, file, body string) Record {
	r := Record{Number: number, File: file, Title: strings.TrimSuffix(file, ".md")}
	if m := heading.FindStringSubmatch(strings.SplitN(body, "\n", 2)[0]); m != nil {
		r.Title = m[2]
	}
	if m := StatusLine.FindStringSubmatch(body); m != nil {
		r.Status = strings.Fields(m[1])[0]
	}
	if m := dateValue.FindStringSubmatch(body); m != nil {
		r.Date = m[1]
	}
	return r
}

// Next returns the first number above every ADR in dir and above extra, the
// numbers already taken elsewhere (for example in other branches). Gaps are
// fine, so a number used by an abandoned branch is simply skipped.
func Next(dir string, extra []int) (int, error) {
	records, err := Load(dir)
	if err != nil {
		return 0, err
	}
	highest := 0
	for _, r := range records {
		highest = max(highest, r.Number)
	}
	for _, n := range extra {
		highest = max(highest, n)
	}
	return highest + 1, nil
}

// New creates NNNN-title.md in dir from template.md and returns its file name.
func New(dir, title, date string, number int) (string, error) {
	slug := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if slug == "" {
		return "", fmt.Errorf("the title %q has no letters or digits", title)
	}
	tpl, err := os.ReadFile(filepath.Join(dir, "template.md"))
	if err != nil {
		return "", err
	}
	text := howToNote.ReplaceAllString(string(tpl), "\n")
	text = strings.Replace(text, "# NNNN. Short title of the decision", fmt.Sprintf("# %04d. %s", number, title), 1)
	text = strings.Replace(text, "- Date: YYYY-MM-DD", "- Date: "+date, 1)
	name := fmt.Sprintf("%04d-%s.md", number, slug)
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	defer file.Close()
	_, err = file.WriteString(strings.TrimRight(text, "\n") + "\n")
	return name, err
}

// Renumber gives the ADR file a new number: it renames the file, fixes its
// heading and rewrites links to it in every Markdown file under root. Use it
// when two parallel PRs took the same number.
func Renumber(root, dir, file string, number int) error {
	m := FileName.FindStringSubmatch(file)
	if m == nil {
		return fmt.Errorf("%s is not named NNNN-short-title.md", file)
	}
	records, err := Load(dir)
	if err != nil {
		return err
	}
	for _, r := range records {
		if r.Number == number {
			return fmt.Errorf("number %04d is already used by %s", number, r.File)
		}
	}
	newFile := fmt.Sprintf("%04d-%s", number, strings.TrimPrefix(file, m[1]+"-"))
	raw, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		return err
	}
	fixed := strings.Replace(string(raw), "# "+m[1]+". ", fmt.Sprintf("# %04d. ", number), 1)
	if err := os.WriteFile(filepath.Join(dir, newFile), []byte(fixed), 0o644); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, file)); err != nil {
		return err
	}
	return rewriteLinks(root, file, newFile)
}

func rewriteLinks(root, oldFile, newFile string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "dist", "vendor":
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".md" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(raw), oldFile) {
			return err
		}
		return os.WriteFile(path, []byte(strings.ReplaceAll(string(raw), oldFile, newFile)), 0o644)
	})
}
