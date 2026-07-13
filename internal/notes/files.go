package notes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func resolveDeepestExistingAncestor(path string) string {
	remaining := []string{filepath.Base(path)}
	current := filepath.Dir(path)
	for {
		if _, err := os.Stat(current); err == nil {
			resolved, err := filepath.EvalSymlinks(current)
			if err == nil {
				parts := append([]string{resolved}, remaining...)
				return filepath.Join(parts...)
			}
			return path
		}
		parent := filepath.Dir(current)
		if parent == current {
			return path
		}
		remaining = append([]string{filepath.Base(current)}, remaining...)
		current = parent
	}
}

func validateVaultPath(filesDir string, relativePath string) (string, error) {
	if relativePath == "" {
		return "", fmt.Errorf("source path is empty")
	}
	if filepath.IsAbs(relativePath) {
		return "", fmt.Errorf("source path must be relative to vault folder")
	}

	joined := filepath.Join(filesDir, relativePath)
	clean := filepath.Clean(joined)

	resolved, err := filepath.EvalSymlinks(clean)
	if err == nil {
		clean = resolved
	} else if os.IsNotExist(err) {
		clean = resolveDeepestExistingAncestor(clean)
	} else {
		return "", fmt.Errorf("resolve vault path: %w", err)
	}

	canonicalFiles, err := filepath.EvalSymlinks(filesDir)
	if err != nil {
		canonicalFiles = filesDir
	}

	rel, relErr := filepath.Rel(canonicalFiles, clean)
	if relErr != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("source path escapes vault folder")
	}

	parts := strings.Split(filepath.ToSlash(relativePath), "/")
	for _, part := range parts {
		if part == ".." {
			return "", fmt.Errorf("source path contains traversal components")
		}
	}

	return clean, nil
}

func writeMarkdownFile(filesDir string, noteID int64, title string, body string) (string, error) {
	name := fmt.Sprintf("%d-%s.md", noteID, slug(title))
	return writeMarkdownFileAt(filesDir, name, body)
}

func writeMarkdownFileAt(filesDir string, relativePath string, body string) (string, error) {
	fullPath, err := validateVaultPath(filesDir, relativePath)
	if err != nil {
		return "", fmt.Errorf("safe vault path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
		return "", fmt.Errorf("create note directories: %w", err)
	}
	if _, err := validateVaultPath(filesDir, relativePath); err != nil {
		return "", fmt.Errorf("safe vault path after MkdirAll: %w", err)
	}
	if err := os.WriteFile(fullPath, []byte(body), 0o600); err != nil {
		return "", fmt.Errorf("write markdown file: %w", err)
	}
	return relativePath, nil
}

func deleteMarkdownFile(filesDir string, relativePath string) error {
	if relativePath == "" {
		return nil
	}
	fullPath, err := validateVaultPath(filesDir, relativePath)
	if err != nil {
		return fmt.Errorf("safe vault path: %w", err)
	}
	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete markdown file: %w", err)
	}
	return nil
}

func slug(input string) string {
	trimmed := strings.TrimSpace(strings.ToLower(input))
	if trimmed == "" {
		return "note"
	}

	var b strings.Builder
	lastDash := false
	for _, r := range trimmed {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '-' || r == '_' || r == '.':
			if !lastDash {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	result := strings.Trim(b.String(), "-")
	if result == "" {
		return "note"
	}
	return result
}
