package platform

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var ErrAtomicWriteFailed = errors.New("atomic write failed")

func AtomicCreate(path string, data []byte, perm os.FileMode) error {
	return AtomicCreateFromReader(path, bytes.NewReader(data), perm)
}

func AtomicCreateFromReader(path string, source io.Reader, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("atomic create: %w", err)
	}
	tmpPath, err := writeAtomicTempFromReader(dir, source, perm)
	if err != nil {
		return fmt.Errorf("atomic create: %w", err)
	}
	defer os.Remove(tmpPath)

	if err := publishNewFile(tmpPath, path); err != nil {
		return fmt.Errorf("atomic create: %w", err)
	}
	if err := syncParentDirectory(dir); err != nil {
		return fmt.Errorf("atomic create: sync parent directory: %w", err)
	}
	return nil
}

func AtomicReplace(path string, data []byte, perm os.FileMode) error {
	return atomicReplace(path, data, perm, replaceFile)
}

func atomicReplace(path string, data []byte, perm os.FileMode, publish func(string, string) error) error {
	return atomicReplaceFromReader(path, bytes.NewReader(data), perm, publish)
}

func AtomicReplaceFromReader(path string, source io.Reader, perm os.FileMode) error {
	return atomicReplaceFromReader(path, source, perm, replaceFile)
}

func atomicReplaceFromReader(path string, source io.Reader, perm os.FileMode, publish func(string, string) error) error {
	dir := filepath.Dir(path)
	tmpPath, err := writeAtomicTempFromReader(dir, source, perm)
	if err != nil {
		return fmt.Errorf("atomic replace: %w", err)
	}
	defer os.Remove(tmpPath)

	if err := publish(tmpPath, path); err != nil {
		return fmt.Errorf("atomic replace: %w: %w", ErrAtomicWriteFailed, err)
	}
	if err := syncParentDirectory(dir); err != nil {
		return fmt.Errorf("atomic replace: sync parent directory: %w", err)
	}
	return nil
}

func writeAtomicTemp(dir string, data []byte, perm os.FileMode) (path string, err error) {
	return writeAtomicTempFromReader(dir, bytes.NewReader(data), perm)
}

func writeAtomicTempFromReader(dir string, source io.Reader, perm os.FileMode) (path string, err error) {
	tmp, err := os.CreateTemp(dir, ".atomic-*")
	if err != nil {
		return "", fmt.Errorf("%w: create temporary file: %w", ErrAtomicWriteFailed, err)
	}
	tmpPath := tmp.Name()
	closed := false
	defer func() {
		if !closed {
			_ = tmp.Close()
		}
		if err != nil {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err = io.Copy(tmp, source); err != nil {
		return "", fmt.Errorf("%w: write temporary file: %w", ErrAtomicWriteFailed, err)
	}
	if err = tmp.Sync(); err != nil {
		return "", fmt.Errorf("%w: sync temporary file: %w", ErrAtomicWriteFailed, err)
	}
	if err = tmp.Chmod(perm); err != nil {
		return "", fmt.Errorf("%w: set temporary file permissions: %w", ErrAtomicWriteFailed, err)
	}
	if err = tmp.Close(); err != nil {
		closed = true
		return "", fmt.Errorf("%w: close temporary file: %w", ErrAtomicWriteFailed, err)
	}
	closed = true
	return tmpPath, nil
}
