package ai

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"logbook/internal/platform"
)

func managedAppData() (string, error) {
	appData, err := platform.AppDataPath()
	if err != nil {
		return "", fmt.Errorf("%w: app-data unavailable", ErrBinaryRejected)
	}
	appData, err = filepath.Abs(filepath.Clean(appData))
	if err != nil {
		return "", fmt.Errorf("%w: app-data unavailable", ErrBinaryRejected)
	}
	return appData, nil
}

func prepareOllamaBinary(binPath string) (string, error) {
	appData, err := managedAppData()
	if err != nil {
		return "", err
	}
	return validateOllamaBinary(appData, binPath)
}

func prepareServePaths(binPath, modelsDir string) (string, string, error) {
	resolvedBin, err := prepareOllamaBinary(binPath)
	if err != nil {
		return "", "", err
	}
	appData, err := managedAppData()
	if err != nil {
		return "", "", err
	}
	resolvedModels, err := validateModelsDir(appData, modelsDir)
	if err != nil {
		return "", "", err
	}
	if err := restrictPreparedPaths(filepath.Dir(resolvedBin), resolvedBin, resolvedModels); err != nil {
		return "", "", err
	}
	return resolvedBin, resolvedModels, nil
}

func validateOllamaBinary(appData, binPath string) (string, error) {
	if strings.TrimSpace(binPath) == "" {
		return "", fmt.Errorf("%w: not a regular file", ErrBinaryRejected)
	}

	absBin, err := filepath.Abs(filepath.Clean(binPath))
	if err != nil {
		return "", fmt.Errorf("%w: not a regular file", ErrBinaryRejected)
	}

	info, err := os.Lstat(absBin)
	if err != nil {
		return "", fmt.Errorf("%w: not a regular file", ErrBinaryRejected)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%w: symlink", ErrBinaryRejected)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: not a regular file", ErrBinaryRejected)
	}

	expectedBin, err := filepath.Abs(filepath.Clean(DefaultOllamaBinPath(appData)))
	if err != nil {
		return "", fmt.Errorf("%w: outside app-data", ErrBinaryRejected)
	}
	if !sameFilePath(absBin, expectedBin) {
		return "", fmt.Errorf("%w: not the bundled binary", ErrBinaryRejected)
	}

	expectedDir := filepath.Dir(expectedBin)
	resolvedExpectedDir, err := resolveDirWithinRoot(appData, expectedDir)
	if err != nil {
		return "", fmt.Errorf("%w: outside app-data", ErrBinaryRejected)
	}

	resolvedBin, err := filepath.EvalSymlinks(absBin)
	if err != nil {
		return "", fmt.Errorf("%w: outside app-data", ErrBinaryRejected)
	}
	resolvedBin, err = filepath.Abs(resolvedBin)
	if err != nil {
		return "", fmt.Errorf("%w: outside app-data", ErrBinaryRejected)
	}
	if !pathWithinRoot(resolvedExpectedDir, resolvedBin) {
		return "", fmt.Errorf("%w: outside app-data", ErrBinaryRejected)
	}
	if err := verifyOrPinBinaryDigest(resolvedBin); err != nil {
		return "", err
	}
	return resolvedBin, nil
}

func validateModelsDir(appData, modelsDir string) (string, error) {
	if strings.TrimSpace(modelsDir) == "" {
		modelsDir = DefaultModelsDir(appData)
	}

	absModels, err := filepath.Abs(filepath.Clean(modelsDir))
	if err != nil {
		return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
	}

	expected := DefaultModelsDir(appData)
	resolvedExpected, err := resolveDirWithinRoot(appData, expected)
	if err != nil {
		return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
	}

	info, err := os.Lstat(absModels)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			resolved, evalErr := filepath.EvalSymlinks(absModels)
			if evalErr != nil || !pathWithinRoot(resolvedExpected, resolved) {
				return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
			}
			absModels = resolved
		} else if !info.IsDir() {
			return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
		}
	case !errors.Is(err, os.ErrNotExist):
		return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
	}

	resolvedModels, err := platform.ResolveExistingPath(absModels)
	if err != nil {
		return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
	}
	if !pathWithinRoot(resolvedExpected, resolvedModels) {
		return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
	}

	if err := os.MkdirAll(resolvedModels, 0o700); err != nil {
		return "", fmt.Errorf("%w: permissions", ErrModelsDirRejected)
	}

	info, err = os.Lstat(resolvedModels)
	if err != nil {
		return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
	}
	final, err := filepath.EvalSymlinks(resolvedModels)
	if err != nil || !pathWithinRoot(resolvedExpected, final) {
		return "", fmt.Errorf("%w: symlink escape", ErrModelsDirRejected)
	}
	return final, nil
}

func resolveDirWithinRoot(root, dir string) (string, error) {
	absDir, err := filepath.Abs(filepath.Clean(dir))
	if err != nil {
		return "", err
	}
	resolved, err := platform.ResolveExistingPath(absDir)
	if err != nil {
		return "", err
	}
	if !pathWithinRoot(root, resolved) {
		return "", fmt.Errorf("escapes root")
	}
	return resolved, nil
}

func sameFilePath(a, b string) bool {
	if a == b {
		return true
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return false
}

func pathWithinRoot(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return false
	}
	return true
}

func restrictPreparedPaths(binDir, binPath, modelsDir string) error {
	if err := platform.RestrictToCurrentUser(binDir); err != nil {
		return fmt.Errorf("%w: permissions", ErrBinaryRejected)
	}
	if _, err := os.Lstat(binPath); err == nil {
		if err := platform.RestrictToCurrentUser(binPath); err != nil {
			return fmt.Errorf("%w: permissions", ErrBinaryRejected)
		}
		if runtime.GOOS != "windows" {
			if err := os.Chmod(binPath, 0o700); err != nil {
				return fmt.Errorf("%w: permissions", ErrBinaryRejected)
			}
		}
	}
	info, err := os.Lstat(binPath)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return fmt.Errorf("%w: not a regular file", ErrBinaryRejected)
	}
	if err := platform.RestrictToCurrentUser(modelsDir); err != nil {
		return fmt.Errorf("%w: permissions", ErrModelsDirRejected)
	}
	return nil
}

func rejectionReason(err error) string {
	if err == nil {
		return "unknown"
	}
	msg := err.Error()
	_, reason, ok := strings.Cut(msg, ": ")
	if !ok || reason == "" {
		return "unknown"
	}
	return reason
}
