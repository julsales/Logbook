package main

import (
	"path/filepath"
	"testing"
)

func TestAppLanguageAndExplicitModelSurviveRestartAndWorkspaceReturn(t *testing.T) {
	firstPath := filepath.Join(t.TempDir(), "first.sqlite3")
	secondPath := filepath.Join(t.TempDir(), "second.sqlite3")
	app := NewApp()
	app.rememberPickedPath(firstPath)
	if _, err := app.CreateWorkspace(firstPath, "First"); err != nil {
		t.Fatal(err)
	}
	if err := app.SetSelectedChatModel("llama3.2:3b"); err != nil {
		t.Fatal(err)
	}
	if err := app.SetAILanguage("pt"); err != nil {
		t.Fatal(err)
	}
	if err := app.CloseWorkspace(); err != nil {
		t.Fatal(err)
	}
	app.rememberPickedPath(secondPath)
	if _, err := app.CreateWorkspace(secondPath, "Second"); err != nil {
		t.Fatal(err)
	}
	if err := app.SetAILanguage("en"); err != nil {
		t.Fatal(err)
	}
	if err := app.CloseWorkspace(); err != nil {
		t.Fatal(err)
	}
	// A new application instance must read SQLite, with no old connection open.
	app = NewApp()
	t.Cleanup(func() { _ = app.CloseWorkspace() })
	for _, test := range []struct{ path, language string }{{secondPath, "en"}, {firstPath, "pt"}} {
		app.rememberPickedPath(test.path)
		if _, err := app.OpenWorkspace(test.path); err != nil {
			t.Fatal(err)
		}
		settings, err := app.GetAILanguage()
		if err != nil || settings.Selected != test.language || settings.Resolved != test.language {
			t.Fatalf("restarted settings=%+v, err=%v", settings, err)
		}
		if test.path == firstPath {
			if err := app.SetAILanguage("ja"); err != nil {
				t.Fatal(err)
			}
			if selected, err := app.SelectedChatModel(); err != nil || selected != "llama3.2:3b" {
				t.Fatalf("language change replaced explicit model: %q, %v", selected, err)
			}
		}
		if err := app.CloseWorkspace(); err != nil {
			t.Fatal(err)
		}
	}
}
