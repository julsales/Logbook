package ai

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"

	"logbook/internal/platform"
)

func pinPathForBinary(binPath string) string {
	return binPath + ".sha256"
}

func verifyOrPinBinaryDigest(binPath string) error {
	sum, err := fileSHA256Hex(binPath)
	if err != nil {
		return fmt.Errorf("%w: checksum", ErrBinaryRejected)
	}
	pin := pinPathForBinary(binPath)
	info, err := os.Lstat(pin)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("%w: checksum", ErrBinaryRejected)
		}
		pinFile, openErr := platform.OpenRegularNoFollow(pin)
		if openErr != nil {
			return fmt.Errorf("%w: checksum", ErrBinaryRejected)
		}
		stored, readErr := io.ReadAll(pinFile)
		_ = pinFile.Close()
		if readErr != nil {
			return fmt.Errorf("%w: checksum", ErrBinaryRejected)
		}
		if subtle.ConstantTimeCompare(bytes.TrimSpace(stored), []byte(sum)) != 1 {
			return fmt.Errorf("%w: checksum mismatch", ErrBinaryRejected)
		}
		return nil
	case errors.Is(err, os.ErrNotExist):
		if writeErr := os.WriteFile(pin, []byte(sum+"\n"), 0o600); writeErr != nil {
			return fmt.Errorf("%w: checksum", ErrBinaryRejected)
		}
		_ = platform.RestrictToCurrentUser(pin)
		return nil
	default:
		return fmt.Errorf("%w: checksum", ErrBinaryRejected)
	}
}

func fileSHA256Hex(path string) (string, error) {
	f, err := platform.OpenNoFollow(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
