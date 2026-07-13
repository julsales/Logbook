package platform

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrAtomicWriteFailed = errors.New("atomic write failed")

func AtomicCreate(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("atomic create: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".atomic-*")
	if err != nil {
		return fmt.Errorf("atomic create: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() { os.Remove(tmpPath) }

	if _, err := tmp.Write(data); err != nil {
		cleanup()
		tmp.Close()
		return fmt.Errorf("atomic create: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		tmp.Close()
		return fmt.Errorf("atomic create: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("atomic create: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := os.Chmod(tmpPath, perm); err != nil {
		cleanup()
		return fmt.Errorf("atomic create: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		cleanup()
		return fmt.Errorf("atomic create: %w: %w", ErrAtomicWriteFailed, err)
	}
	return nil
}

func AtomicReplace(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".atomic-*")
	if err != nil {
		return fmt.Errorf("atomic replace: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() { os.Remove(tmpPath) }

	if _, err := tmp.Write(data); err != nil {
		cleanup()
		tmp.Close()
		return fmt.Errorf("atomic replace: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		tmp.Close()
		return fmt.Errorf("atomic replace: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("atomic replace: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := os.Chmod(tmpPath, perm); err != nil {
		cleanup()
		return fmt.Errorf("atomic replace: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		cleanup()
		return fmt.Errorf("atomic replace: %w: %w", ErrAtomicWriteFailed, err)
	}
	return nil
}
