package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var errPathNotPicked = errors.New("path was not picker-approved; it was not chosen with a native file picker")

func (a *App) rememberPickedPath(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	a.sourceImports.Remember(path)
	canonical, err := canonicalizePickedPath(path)
	if err != nil {
		return
	}
	a.pickedMu.Lock()
	defer a.pickedMu.Unlock()
	if a.pickedPaths == nil {
		a.pickedPaths = make(map[string]struct{})
	}
	a.pickedPaths[canonical] = struct{}{}
}

func (a *App) requirePickedPath(path string) error {
	return a.lookupPickedPath(path, true)
}

func (a *App) requirePickedWorkspacePath(path string) error {
	return a.lookupPickedPath(path, false)
}

func (a *App) lookupPickedPath(path string, consume bool) error {
	canonical, err := canonicalizePickedPath(path)
	if err != nil {
		return errPathNotPicked
	}
	a.pickedMu.Lock()
	defer a.pickedMu.Unlock()
	if _, ok := a.pickedPaths[canonical]; !ok {
		return errPathNotPicked
	}
	if consume {
		delete(a.pickedPaths, canonical)
	}
	return nil
}

func (a *App) rememberPickedResult(path string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	a.rememberPickedPath(path)
	return path, nil
}

func canonicalizePickedPath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errPathNotPicked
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
