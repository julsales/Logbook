package preferences

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReportsFirstRunWhenNothingWasSaved(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "preferences.json"))

	prefs, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if prefs.SetupCompleted {
		t.Fatal("SetupCompleted = true on a fresh install, want false")
	}
	if prefs.Theme != "" || prefs.Language != "" {
		t.Fatalf("fresh preferences = %+v, want empty theme and language", prefs)
	}
}

func TestCompleteSetupSurvivesANewStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "preferences.json")
	if err := NewStore(path).CompleteSetup(); err != nil {
		t.Fatalf("CompleteSetup() error = %v", err)
	}

	prefs, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !prefs.SetupCompleted {
		t.Fatal("SetupCompleted = false after CompleteSetup, want true")
	}
}

func TestSavingAThemeOrLanguageKeepsTheSetupFlag(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "preferences.json"))
	if err := store.CompleteSetup(); err != nil {
		t.Fatalf("CompleteSetup() error = %v", err)
	}
	if err := store.SetTheme("light"); err != nil {
		t.Fatalf("SetTheme() error = %v", err)
	}
	if err := store.SetLanguage("pt-BR"); err != nil {
		t.Fatalf("SetLanguage() error = %v", err)
	}

	prefs, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Preferences{SetupCompleted: true, Theme: "light", Language: "pt-BR"}
	if prefs != want {
		t.Fatalf("Load() = %+v, want %+v", prefs, want)
	}
}

func TestSetThemeAndLanguageRejectUnknownValues(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "preferences.json"))
	if err := store.SetTheme("sepia"); err == nil {
		t.Fatal("SetTheme(sepia) error = nil, want a rejection")
	}
	if err := store.SetLanguage("xx"); err == nil {
		t.Fatal("SetLanguage(xx) error = nil, want a rejection")
	}
}

func TestLoadTreatsADamagedFileAsFirstRunWithoutFailing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	prefs, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load() error = %v, want the defaults", err)
	}
	if prefs != (Preferences{}) {
		t.Fatalf("Load() = %+v, want zero preferences", prefs)
	}
}

func TestLoadDropsValuesAnotherVersionWrote(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	if err := os.WriteFile(path, []byte(`{"setupCompleted":true,"theme":"sepia","language":"xx"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	prefs, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Preferences{SetupCompleted: true}
	if prefs != want {
		t.Fatalf("Load() = %+v, want %+v", prefs, want)
	}
}

func TestAnInstallThatAlreadyHasAWorkspaceNeverSeesTheSetup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")

	prefs, err := NewStore(path).LoadForInstall(true)
	if err != nil {
		t.Fatalf("LoadForInstall() error = %v", err)
	}
	if !prefs.SetupCompleted {
		t.Fatal("SetupCompleted = false with an existing workspace, want true")
	}

	// The answer is remembered, so removing the workspace later does not bring
	// the setup back.
	again, err := NewStore(path).LoadForInstall(false)
	if err != nil {
		t.Fatalf("LoadForInstall() error = %v", err)
	}
	if !again.SetupCompleted {
		t.Fatal("SetupCompleted was not persisted for the existing install")
	}
}

func TestAFreshInstallWithoutAWorkspaceSeesTheSetup(t *testing.T) {
	prefs, err := NewStore(filepath.Join(t.TempDir(), "preferences.json")).LoadForInstall(false)
	if err != nil {
		t.Fatalf("LoadForInstall() error = %v", err)
	}
	if prefs.SetupCompleted {
		t.Fatal("SetupCompleted = true on a fresh install, want false")
	}
}

func TestTextSizeIsSavedWithTheOtherPreferences(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "preferences.json"))
	if err := store.SetTheme("dark"); err != nil {
		t.Fatalf("SetTheme() error = %v", err)
	}
	if err := store.SetTextSize("large"); err != nil {
		t.Fatalf("SetTextSize() error = %v", err)
	}

	prefs, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Preferences{Theme: "dark", TextSize: "large"}
	if prefs != want {
		t.Fatalf("Load() = %+v, want %+v", prefs, want)
	}
}

func TestTextSizeRejectsAndDropsUnknownValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	store := NewStore(path)
	if err := store.SetTextSize("huge"); err == nil {
		t.Fatal("SetTextSize(huge) error = nil, want a rejection")
	}

	if err := os.WriteFile(path, []byte(`{"textSize":"huge","theme":"light"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	prefs, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if prefs.TextSize != "" || prefs.Theme != "light" {
		t.Fatalf("Load() = %+v, want the unknown text size dropped and the theme kept", prefs)
	}
}

func TestAutoIsAValidInterfaceLanguageAndPersists(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "preferences.json"))
	if err := store.SetLanguage("auto"); err != nil {
		t.Fatalf("SetLanguage(auto) error = %v", err)
	}
	prefs, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if prefs.Language != "auto" {
		t.Fatalf("Language = %q, want auto", prefs.Language)
	}
}

func TestResolveLanguageFollowsTheSystemLocale(t *testing.T) {
	cases := map[string]string{
		"pt_BR.UTF-8": "pt-BR",
		"pt-PT":       "pt-BR",
		"pt":          "pt-BR",
		"PT_BR":       "pt-BR",
		"en_US.UTF-8": "en",
		"de_DE":       "en",
		"C":           "en",
		"":            "en",
	}
	for locale, want := range cases {
		if got := ResolveLanguage(locale); got != want {
			t.Errorf("ResolveLanguage(%q) = %q, want %q", locale, got, want)
		}
	}
}
