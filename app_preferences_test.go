package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFirstRunSetupShowsOnlyUntilItIsCompletedOnce(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	fresh, err := NewApp().GetPreferences()
	if err != nil {
		t.Fatalf("GetPreferences() error = %v", err)
	}
	if fresh.SetupCompleted {
		t.Fatal("SetupCompleted = true on the first launch, want false")
	}

	if err := NewApp().CompleteFirstRunSetup(); err != nil {
		t.Fatalf("CompleteFirstRunSetup() error = %v", err)
	}

	// A later launch, with or without a workspace, never asks again.
	later, err := NewApp().GetPreferences()
	if err != nil {
		t.Fatalf("GetPreferences() error = %v", err)
	}
	if !later.SetupCompleted {
		t.Fatal("SetupCompleted = false on a later launch, want true")
	}
}

func TestAnExistingWorkspaceSkipsTheFirstRunSetup(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	if _, err := app.CreateDefaultWorkspace("Field Notes"); err != nil {
		t.Fatalf("CreateDefaultWorkspace() error = %v", err)
	}
	if err := app.CloseWorkspace(); err != nil {
		t.Fatalf("CloseWorkspace() error = %v", err)
	}

	prefs, err := NewApp().GetPreferences()
	if err != nil {
		t.Fatalf("GetPreferences() error = %v", err)
	}
	if !prefs.SetupCompleted {
		t.Fatal("SetupCompleted = false for an install that already has a workspace")
	}
}

func TestThemeAndInterfaceLanguageArePersisted(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	if err := app.SetThemePreference("light"); err != nil {
		t.Fatalf("SetThemePreference() error = %v", err)
	}
	if err := app.SetInterfaceLanguage("pt-BR"); err != nil {
		t.Fatalf("SetInterfaceLanguage() error = %v", err)
	}
	if err := app.SetThemePreference("neon"); err == nil {
		t.Fatal("SetThemePreference(neon) error = nil, want a rejection")
	}

	prefs, err := NewApp().GetPreferences()
	if err != nil {
		t.Fatalf("GetPreferences() error = %v", err)
	}
	if prefs.Theme != "light" || prefs.Language != "pt-BR" {
		t.Fatalf("GetPreferences() = %+v, want light and pt-BR", prefs)
	}
}

func TestImportPDFFileRejectsAPathThePickerDidNotReturn(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	path := filepath.Join(t.TempDir(), "notes.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.4"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := app.ImportPDFFile(path); err == nil {
		t.Fatal("ImportPDFFile() error = nil for an unpicked path, want a rejection")
	}
}

func TestNoteTextSizeIsPersisted(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := NewApp().SetTextSizePreference("small"); err != nil {
		t.Fatalf("SetTextSizePreference() error = %v", err)
	}
	if err := NewApp().SetTextSizePreference("enormous"); err == nil {
		t.Fatal("SetTextSizePreference(enormous) error = nil, want a rejection")
	}

	prefs, err := NewApp().GetPreferences()
	if err != nil {
		t.Fatalf("GetPreferences() error = %v", err)
	}
	if prefs.TextSize != "small" {
		t.Fatalf("TextSize = %q, want small", prefs.TextSize)
	}
}

func TestSystemInterfaceLanguageFollowsTheSystemLocale(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the locale comes from the environment only on Linux")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	cases := map[string]string{"pt_BR.UTF-8": "pt-BR", "en_US.UTF-8": "en", "de_DE.UTF-8": "en", "": ""}
	for locale, want := range cases {
		t.Setenv("LC_ALL", locale)
		t.Setenv("LC_MESSAGES", "")
		t.Setenv("LANG", "")
		if got := app.SystemInterfaceLanguage(); got != want {
			t.Errorf("SystemInterfaceLanguage() with %q = %q, want %q", locale, got, want)
		}
	}
}

func TestAutoIsAnInterfaceLanguageThePersistedPreferenceKeeps(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := NewApp().SetInterfaceLanguage("auto"); err != nil {
		t.Fatalf("SetInterfaceLanguage(auto) error = %v", err)
	}
	prefs, err := NewApp().GetPreferences()
	if err != nil {
		t.Fatalf("GetPreferences() error = %v", err)
	}
	if prefs.Language != "auto" {
		t.Fatalf("Language = %q, want auto", prefs.Language)
	}
}
