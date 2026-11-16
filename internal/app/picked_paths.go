package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// ErrPathNotPicked is returned when a path was not approved by a native file picker.
var ErrPathNotPicked = errors.New("path was not picker-approved; it was not chosen with a native file picker")

// PickedPaths remembers paths the user chose with a native file picker, so
// bound methods only touch files the user explicitly selected.
type PickedPaths struct {
	mu    sync.Mutex
	paths map[string]struct{}
}

// NewPickedPaths returns an empty picker-approval set.
func NewPickedPaths() *PickedPaths {
	return &PickedPaths{paths: make(map[string]struct{})}
}

// Remember approves path. Empty or unresolvable paths are ignored.
func (p *PickedPaths) Remember(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	canonical, err := canonicalizePickedPath(path)
	if err != nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.paths == nil {
		p.paths = make(map[string]struct{})
	}
	p.paths[canonical] = struct{}{}
}

// Require checks that path was approved and consumes the approval.
func (p *PickedPaths) Require(path string) error {
	return p.Lookup(path, true)
}

// RequireWorkspace checks that path was approved without consuming it, so a
// workspace can be reopened.
func (p *PickedPaths) RequireWorkspace(path string) error {
	return p.Lookup(path, false)
}

// Lookup checks that path was approved, consuming the approval when consume is true.
func (p *PickedPaths) Lookup(path string, consume bool) error {
	canonical, err := canonicalizePickedPath(path)
	if err != nil {
		return ErrPathNotPicked
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.paths[canonical]; !ok {
		return ErrPathNotPicked
	}
	if consume {
		delete(p.paths, canonical)
	}
	return nil
}

func canonicalizePickedPath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", ErrPathNotPicked
	}
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(abs); err == nil {
		if resolved, err := filepath.EvalSymlinks(abs); err == nil {
			return resolved, nil
		}
	}
	return abs, nil
}
