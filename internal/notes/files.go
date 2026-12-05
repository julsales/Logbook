package notes

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"logbook/internal/platform"
)

func validateVaultPath(filesDir string, relativePath string) (string, error) {
	if relativePath == "" {
		return "", fmt.Errorf("source path is empty")
	}
	// Windows treats "/outside.md" as relative (no volume), so reject rooted paths explicitly.
	if filepath.IsAbs(relativePath) || filepath.VolumeName(relativePath) != "" || strings.HasPrefix(filepath.ToSlash(relativePath), "/") {
		return "", fmt.Errorf("source path must be relative to vault folder")
	}
	cleanRelative := filepath.Clean(relativePath)
	if cleanRelative == "." {
		return "", fmt.Errorf("source path must name a file inside the vault folder")
	}
	for _, part := range strings.Split(filepath.ToSlash(relativePath), "/") {
		if part == ".." {
			return "", fmt.Errorf("source path contains traversal components")
		}
	}

	canonicalFiles, err := filepath.EvalSymlinks(filepath.Clean(filesDir))
	if err != nil {
		return "", fmt.Errorf("resolve vault root: %w", err)
	}
	resolved, err := resolveDeepestExistingAncestor(filepath.Join(canonicalFiles, cleanRelative))
	if err != nil {
		return "", fmt.Errorf("resolve vault path: %w", err)
	}
	rel, err := filepath.Rel(canonicalFiles, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("source path escapes vault folder")
	}
	return resolved, nil
}

func readVaultFileLimited(path string, limit int64) ([]byte, os.FileInfo, error) {
	f, err := platform.OpenRegularNoFollow(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}
	body, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(body)) > limit {
		return nil, nil, fmt.Errorf("file exceeds %d byte limit", limit)
	}
	return body, info, nil
}

func readVaultMarkdown(path string) ([]byte, error) {
	body, _, err := readVaultFileLimited(path, MaxMarkdownFileBytes)
	return body, err
}

func resolveDeepestExistingAncestor(path string) (string, error) {
	current := filepath.Clean(path)
	var missing []string
	for {
		resolved, err := filepath.EvalSymlinks(current)
		if err == nil {
			parts := append([]string{resolved}, missing...)
			return filepath.Join(parts...), nil
		}
		if !os.IsNotExist(err) {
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

func writeMarkdownFile(filesDir string, folder string, noteID int64, title string, body string) (string, error) {
	name := path.Join(folder, fmt.Sprintf("%d-%s.md", noteID, slug(title)))
	return createMarkdownFileAt(filesDir, name, body)
}

func createMarkdownFileAt(filesDir string, relativePath string, body string) (string, error) {
	fullPath, err := prepareMarkdownPath(filesDir, relativePath)
	if err != nil {
		return "", err
	}
	if err := platform.AtomicCreate(fullPath, []byte(body), 0o600); err != nil {
		return "", fmt.Errorf("create markdown file: %w", err)
	}
	return relativePath, nil
}

func replaceMarkdownFileAt(filesDir string, relativePath string, body string) (string, error) {
	fullPath, err := prepareMarkdownPath(filesDir, relativePath)
	if err != nil {
		return "", err
	}
	if err := platform.AtomicReplace(fullPath, []byte(body), 0o600); err != nil {
		return "", fmt.Errorf("replace markdown file: %w", err)
	}
	return relativePath, nil
}

func prepareMarkdownPath(filesDir string, relativePath string) (string, error) {
	fullPath, err := validateVaultPath(filesDir, relativePath)
	if err != nil {
		return "", fmt.Errorf("safe vault path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o700); err != nil {
		return "", fmt.Errorf("create note directories: %w", err)
	}
	fullPath, err = validateVaultPath(filesDir, relativePath)
	if err != nil {
		return "", fmt.Errorf("safe vault path after creating directories: %w", err)
	}
	return fullPath, nil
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
