package notes

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"logbook/internal/platform"
)

func validateVaultPath(filesDir string, relativePath string) (string, error) {
	if relativePath == "" {
		return "", fmt.Errorf("source path is empty")
	}
	if filepath.IsAbs(relativePath) {
		return "", fmt.Errorf("source path must be relative to vault folder")
	}
	parts := strings.Split(filepath.ToSlash(relativePath), "/")
	for _, part := range parts {
		if part == ".." {
			return "", fmt.Errorf("source path contains traversal components")
		}
	}
	canonicalRoot, err := filepath.EvalSymlinks(filesDir)
	if err != nil {
		return "", fmt.Errorf("resolve vault root: %w", err)
	}
	joined := filepath.Join(filesDir, relativePath)
	clean := filepath.Clean(joined)
	resolved := resolveDeepestExistingAncestor(clean)
	if resolved == "" {
		return "", fmt.Errorf("resolve vault path")
	}
	rel, err := filepath.Rel(canonicalRoot, resolved)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", fmt.Errorf("source path escapes vault folder")
	}
	return clean, nil
}

func resolveDeepestExistingAncestor(path string) string {
	clean := filepath.Clean(path)
	for {
		resolved, err := filepath.EvalSymlinks(clean)
		if err == nil {
			return filepath.Clean(resolved)
		}
		if !os.IsNotExist(err) {
			return ""
		}
		parent := filepath.Dir(clean)
		if parent == clean {
			return ""
		}
		resolvedParent, parentErr := filepath.EvalSymlinks(parent)
		if parentErr != nil {
			clean = parent
			continue
		}
		relToParent, relErr := filepath.Rel(parent, path)
		if relErr != nil {
			return ""
		}
		return filepath.Clean(filepath.Join(resolvedParent, relToParent))
	}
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
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create note directories: %w", err)
	}
	revalidated, revalidateErr := validateVaultPath(filesDir, relativePath)
	if revalidateErr != nil {
		return "", fmt.Errorf("safe vault path after mkdir: %w", revalidateErr)
	}
	_ = revalidated
	if err := platform.AtomicReplace(fullPath, []byte(body), 0o600); err != nil {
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