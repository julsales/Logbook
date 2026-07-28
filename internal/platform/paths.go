package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func AppDataPath(elem ...string) (string, error) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		var err error
		configDir, err = os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve user config dir: %w", err)
		}
	}
	if !filepath.IsAbs(configDir) {
		return "", fmt.Errorf("resolve user config dir: path is not absolute")
	}
	if err := rejectTraversal(configDir); err != nil {
		return "", err
	}
	for _, part := range elem {
		if err := rejectTraversal(part); err != nil {
			return "", err
		}
	}

	root, err := resolveLogbookRoot(configDir)
	if err != nil {
		return "", err
	}

	target := filepath.Join(append([]string{root}, elem...)...)
	resolved, err := resolveWithinRoot(root, target)
	if err != nil {
		return "", err
	}

	return resolved, nil
}

func resolveLogbookRoot(configDir string) (string, error) {
	cleanConfig, err := filepath.Abs(filepath.Clean(configDir))
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}

	resolvedConfig, err := filepath.EvalSymlinks(cleanConfig)
	if err == nil {
		cleanConfig = resolvedConfig
	} else if !os.IsNotExist(err) {
		if info, statErr := os.Stat(cleanConfig); statErr != nil || !info.IsDir() {
			return "", fmt.Errorf("resolve user config dir: %w", err)
		}
	}

	return filepath.Join(cleanConfig, "Logbook"), nil
}

func resolveWithinRoot(root string, target string) (string, error) {
	cleanTarget, err := filepath.Abs(filepath.Clean(target))
	if err != nil {
		return "", fmt.Errorf("resolve app data path: %w", err)
	}

	resolvedTarget, err := resolveExistingPath(cleanTarget)
	if err != nil {
		return "", fmt.Errorf("resolve app data path: %w", err)
	}

	rel, err := filepath.Rel(root, resolvedTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("app data path escapes app data root")
	}

	return resolvedTarget, nil
}

func resolveExistingPath(path string) (string, error) {
	current := filepath.Clean(path)
	var missing []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			return filepath.Join(append([]string{resolved}, missing...)...), nil
		}
		if !os.IsNotExist(err) {
			if info, statErr := os.Stat(current); statErr == nil && info.IsDir() {
				return filepath.Join(append([]string{current}, missing...)...), nil
			}
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", err
		}
		missing = append([]string{filepath.Base(current)}, missing...)
		current = parent
	}
}

func rejectTraversal(path string) error {
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if part == ".." {
			return fmt.Errorf("app data path contains traversal components")
		}
	}
	return nil
}

func LogFilePath() (string, error) {
	return AppDataPath("logs", "logbook.jsonl")
}

func WorkspaceDatabasePath() (string, error) {
	return AppDataPath("workspace.sqlite3")
}

func WorkspaceFilesDir() (string, error) {
	return AppDataPath("files")
}
