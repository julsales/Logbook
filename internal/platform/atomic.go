package platform

import (
	"fmt"
	"os"
	"path/filepath"
)

type tempFile struct {
	f    *os.File
	path string
}

func (t *tempFile) cleanup() {
	if t.f != nil {
		t.f.Close()
	}
	if t.path != "" {
		os.Remove(t.path)
	}
}

func AtomicReplace(destPath string, data []byte, perm os.FileMode) error {
	return atomicWrite(destPath, data, perm, false)
}

func AtomicCreate(destPath string, data []byte, perm os.FileMode) error {
	return atomicWrite(destPath, data, perm, true)
}

func atomicWrite(destPath string, data []byte, perm os.FileMode, noClobber bool) error {
	dir := filepath.Dir(destPath)

	if noClobber {
		if _, err := os.Stat(destPath); err == nil {
			return fmt.Errorf("destination already exists: %s", destPath)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("stat destination: %w", err)
		}
	}

	f, err := os.CreateTemp(dir, ".atomic-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmp := &tempFile{f: f, path: f.Name()}
	defer tmp.cleanup()

	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	tmp.f = nil

	if err := os.Rename(tmp.path, destPath); err != nil {
		return fmt.Errorf("rename temp file to destination: %w", err)
	}
	tmp.path = ""

	return nil
}