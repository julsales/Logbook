package chat

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

const PrepromptSettingKey = "chat.preprompt"

func (s *Service) GetPreprompt() (string, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return "", err
	}
	return getSetting(current.DB(), PrepromptSettingKey)
}

func (s *Service) SetPreprompt(text string) error {
	current, err := s.currentWorkspace()
	if err != nil {
		return err
	}
	return setSetting(current.DB(), PrepromptSettingKey, text)
}

func getSetting(db *sql.DB, key string) (string, error) {
	var value string
	err := db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return value, nil
}

func setSetting(db *sql.DB, key, value string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := db.Exec(
		`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now,
	)
	if err != nil {
		return fmt.Errorf("set setting %q: %w", key, err)
	}
	return nil
}

func buildInstructionsWithPreprompt(mode, message, preprompt string) (string, bool) {
	prefix, ok := stylePrefix(mode)
	if !ok {
		return "", false
	}
	trimmedPreprompt := strings.TrimSpace(preprompt)
	if trimmedPreprompt == "" {
		return prefix + "\n\n" + message, true
	}
	return prefix + "\n\n" + trimmedPreprompt + "\n\n" + message, true
}
