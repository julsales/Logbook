// Command adr lists, creates and renumbers the decision records in
// docs/decisions. The ADR files are the only index (ADR 0055).
//
//	go run ./cmd/adr list [--all]
//	go run ./cmd/adr new "Title of the decision"
//	go run ./cmd/adr renumber NNNN-file.md [number]
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"logbook/internal/adr"
)

const usage = `usage:
  adr list [--all]              decisions in force (all of them with --all)
  adr new "Title"               create the next ADR from the template
  adr renumber FILE [number]    give an ADR a new number (default: the next free one)`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "adr:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	root := repoRoot()
	dir := filepath.Join(root, "docs", "decisions")
	switch args[0] {
	case "list":
		return list(dir, len(args) > 1 && args[1] == "--all", out)
	case "new":
		if len(args) != 2 {
			return errors.New(usage)
		}
		return create(root, dir, args[1], out)
	case "renumber":
		if len(args) < 2 || len(args) > 3 {
			return errors.New(usage)
		}
		return renumber(root, dir, args[1:], out)
	}
	return errors.New(usage)
}

func list(dir string, all bool, out io.Writer) error {
	records, err := adr.Load(dir)
	if err != nil {
		return err
	}
	for _, r := range records {
		switch {
		case all:
			fmt.Fprintf(out, "%04d  %-10s %s  %s\n", r.Number, r.Status, r.Date, r.Title)
		case r.InForce():
			fmt.Fprintf(out, "%04d  %s\n", r.Number, r.Title)
		}
	}
	return nil
}

func create(root, dir, title string, out io.Writer) error {
	number, err := adr.Next(dir, numbersInRemoteBranches(root))
	if err != nil {
		return err
	}
	name, err := adr.New(dir, title, time.Now().Format("2006-01-02"), number)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "created docs/decisions/%s\nFill it in; there is no index to update.\n", name)
	return nil
}

func renumber(root, dir string, args []string, out io.Writer) error {
	file := filepath.Base(args[0])
	number := 0
	if len(args) == 2 {
		n, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("%q is not a number", args[1])
		}
		number = n
	} else {
		n, err := adr.Next(dir, numbersInRemoteBranches(root))
		if err != nil {
			return err
		}
		number = n
	}
	if err := adr.Renumber(root, dir, file, number); err != nil {
		return err
	}
	fmt.Fprintf(out, "renumbered %s to %04d. Check that the text of the ADR and of other docs does not still say the old number.\n", file, number)
	return nil
}

var adrPath = regexp.MustCompile(`docs/decisions/(\d{4})-[^/]+\.md$`)

// numbersInRemoteBranches returns the ADR numbers used on any remote branch, so
// a new ADR does not take a number an open PR already uses. It is best effort:
// without git or remotes it returns nothing. Run `git fetch` first for fresh data.
func numbersInRemoteBranches(root string) []int {
	refs, err := git(root, "for-each-ref", "--format=%(refname)", "refs/remotes")
	if err != nil {
		return nil
	}
	seen := map[int]bool{}
	var numbers []int
	for _, ref := range strings.Fields(refs) {
		files, err := git(root, "ls-tree", "-r", "--name-only", ref, "docs/decisions")
		if err != nil {
			continue
		}
		for _, f := range strings.Fields(files) {
			if m := adrPath.FindStringSubmatch(f); m != nil {
				n, _ := strconv.Atoi(m[1])
				if !seen[n] {
					seen[n] = true
					numbers = append(numbers, n)
				}
			}
		}
	}
	return numbers
}

func repoRoot() string {
	if top, err := git(".", "rev-parse", "--show-toplevel"); err == nil {
		return strings.TrimSpace(top)
	}
	return "."
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return string(out), err
}
