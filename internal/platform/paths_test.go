package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppDataPathHonorsExplicitConfigDirectory(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	got, err := AppDataPath("workspace.sqlite3")
	if err != nil {
		t.Fatalf("AppDataPath() error = %v", err)
	}

	resolvedConfigDir, err := ResolveExistingPath(configDir)
	if err != nil {
		t.Fatalf("ResolveExistingPath() error = %v", err)
	}
	want := filepath.Join(resolvedConfigDir, "Logbook", "workspace.sqlite3")
	if got != want {
		t.Fatalf("AppDataPath() = %q, want %q", got, want)
	}
}

func TestAppDataPathRejectsRelativeConfigRoot(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "relative-config")

	_, err := AppDataPath("workspace.sqlite3")
	if err == nil {
		t.Fatal("AppDataPath() error = nil, want relative config rejection")
	}
	if !strings.Contains(err.Error(), "path is not absolute") {
		t.Fatalf("AppDataPath() error = %q, want absolute path rejection", err)
	}
}

func TestAppDataPathRejectsTraversalComponents(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	cases := [][]string{
		{".."},
		{"nested", "..", "escape.sqlite3"},
	}
	for _, elem := range cases {
		_, err := AppDataPath(elem...)
		if err == nil {
			t.Fatalf("AppDataPath(%v) error = nil, want traversal rejection", elem)
		}
		if !strings.Contains(err.Error(), "traversal") {
			t.Fatalf("AppDataPath(%v) error = %q, want traversal rejection", elem, err)
		}
	}
}

func TestAppDataPathRejectsSymlinkEscape(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)

	outsideDir := t.TempDir()
	logbookDir := filepath.Join(configDir, "Logbook")
	if err := os.MkdirAll(logbookDir, 0o700); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	linkPath := filepath.Join(logbookDir, "escape-link")
	if err := os.Symlink(outsideDir, linkPath); err != nil {
		t.Skipf("symlink creation failed: %v", err)
	}

	_, err := AppDataPath("escape-link", "workspace.sqlite3")
	if err == nil {
		t.Fatal("AppDataPath() error = nil, want symlink escape rejection")
	}
	if !strings.Contains(err.Error(), "escapes app data root") {
		t.Fatalf("AppDataPath() error = %q, want escape rejection", err)
	}
}
