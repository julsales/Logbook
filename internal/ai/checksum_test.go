package ai

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateOllamaBinaryPinsThenRejectsTamper(t *testing.T) {
	appData := setupIsolatedAppData(t)
	binPath := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatalf("mkdir ollama bin dir: %v", err)
	}
	if err := os.WriteFile(binPath, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := validateOllamaBinary(appData, binPath); err != nil {
		t.Fatalf("validateOllamaBinary() first pin error = %v", err)
	}
	if _, err := os.Stat(pinPathForBinary(binPath)); err != nil {
		t.Fatalf("pin file missing: %v", err)
	}

	if err := os.WriteFile(binPath, []byte("#!/bin/sh\nevil\n"), 0o755); err != nil {
		t.Fatalf("WriteFile() tamper error = %v", err)
	}
	_, err := validateOllamaBinary(appData, binPath)
	if err == nil {
		t.Fatal("validateOllamaBinary() error = nil, want checksum mismatch")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("validateOllamaBinary() error = %v, want ErrBinaryRejected", err)
	}
	if !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("validateOllamaBinary() error = %v, want checksum reason", err)
	}
}

func TestValidateOllamaBinaryRejectsSymlinkPin(t *testing.T) {
	appData := setupIsolatedAppData(t)
	binPath := DefaultOllamaBinPath(appData)
	if err := os.MkdirAll(filepath.Dir(binPath), 0o755); err != nil {
		t.Fatalf("mkdir ollama bin dir: %v", err)
	}
	if err := os.WriteFile(binPath, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	outside := filepath.Join(t.TempDir(), "pin.txt")
	if err := os.WriteFile(outside, []byte("deadbeef\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() pin target error = %v", err)
	}
	if err := os.Symlink(outside, pinPathForBinary(binPath)); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	_, err := validateOllamaBinary(appData, binPath)
	if err == nil {
		t.Fatal("validateOllamaBinary() error = nil, want symlink pin rejection")
	}
	if !errors.Is(err, ErrBinaryRejected) {
		t.Fatalf("validateOllamaBinary() error = %v, want ErrBinaryRejected", err)
	}
}
