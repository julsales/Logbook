package main

import (
	"fmt"
	"path/filepath"
)

func canonicalPickedPath(path string) string {
	clean := filepath.Clean(path)
	abs, err := filepath.Abs(clean)
	if err != nil {
		return clean
	}
	return abs
}

func (a *App) rememberPickedPath(path string) {
	if path == "" {
		return
	}
	key := canonicalPickedPath(path)
	a.pickedMu.Lock()
	defer a.pickedMu.Unlock()
	if a.pickedPaths == nil {
		a.pickedPaths = make(map[string]struct{})
	}
	a.pickedPaths[key] = struct{}{}
}

func (a *App) requirePickedPath(path string) error {
	if path == "" {
		return fmt.Errorf("path is not picker-approved")
	}
	key := canonicalPickedPath(path)
	a.pickedMu.Lock()
	defer a.pickedMu.Unlock()
	if _, ok := a.pickedPaths[key]; ok {
		return nil
	}
	return fmt.Errorf("path is not picker-approved")
}
