package main

import (
	"os"

	"logbook/internal/ai"
	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/preferences"
	"logbook/internal/workspace"
)

// MachineSummary is what the first-run setup shows about this computer.
type MachineSummary struct {
	RAMGB  float64 `json:"ramGB"`
	VRAMGB float64 `json:"vramGB"`
}

func newPreferencesStore() *preferences.Store {
	path, err := platform.AppDataPath(preferences.FileName)
	if err != nil {
		path = ""
	}
	return preferences.NewStore(path)
}

// GetPreferences returns the installation preferences. SetupCompleted is false
// only on the first launch ever.
func (a *App) GetPreferences() (preferences.Preferences, error) {
	return a.preferences.LoadForInstall(defaultWorkspaceExists())
}

func (a *App) CompleteFirstRunSetup() error {
	return a.preferences.CompleteSetup()
}

func (a *App) SetThemePreference(theme string) error {
	return a.preferences.SetTheme(theme)
}

func (a *App) SetInterfaceLanguage(code string) error {
	return a.preferences.SetLanguage(code)
}

// SystemInterfaceLanguage is the interface language Auto resolves to on this
// computer: "pt-BR" or "en". It is empty when the system locale is unknown, so
// the window can use its own.
func (a *App) SystemInterfaceLanguage() string {
	locale := platform.SystemLocale()
	if locale == "" {
		return ""
	}
	return preferences.ResolveLanguage(locale)
}

// SetTextSizePreference saves the size of note text: small, medium or large.
func (a *App) SetTextSizePreference(size string) error {
	return a.preferences.SetTextSize(size)
}

func (a *App) MachineSummary() MachineSummary {
	hardware := ai.ProbeHardware()
	return MachineSummary{RAMGB: hardware.RAMGB, VRAMGB: hardware.VRAMGB}
}

// ImportPDFFile imports a PDF the native picker returned as one note.
func (a *App) ImportPDFFile(path string) (notes.Note, error) {
	if err := a.requirePickedPath(path); err != nil {
		return notes.Note{}, err
	}
	if err := a.ensureWorkspaceForImport(); err != nil {
		return notes.Note{}, err
	}
	return a.ingest.ImportPDF(path)
}

func defaultWorkspaceExists() bool {
	path, err := workspace.DefaultWorkspacePath()
	if err != nil {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
