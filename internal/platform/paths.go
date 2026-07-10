package platform

import (
	"fmt"
	"os"
	"path/filepath"
)

func AppDataPath(elem ...string) (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}

	parts := append([]string{configDir, "Logbook"}, elem...)
	return filepath.Join(parts...), nil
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
