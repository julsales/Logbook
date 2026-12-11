package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"logbook/internal/ai"
	appinfra "logbook/internal/app"
	"logbook/internal/generalchat"
	"logbook/internal/notebooks"
	"logbook/internal/notes"
	"logbook/internal/quizgen"
	"logbook/internal/quizzes"
	"logbook/internal/studyactions"
	"logbook/internal/summaries"
	"logbook/internal/testing/dbtest"
	"logbook/internal/testing/loopback"
	"logbook/internal/workspace"
)

func TestAppCreatesAndOpensWorkspace(t *testing.T) {
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)

	created, err := app.CreateWorkspace(workspacePath, "Field Notes")
	if err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	if created.Name != "Field Notes" {
		t.Fatalf("created.Name = %q, want %q", created.Name, "Field Notes")
	}

	if err := app.CloseWorkspace(); err != nil {
		t.Fatalf("CloseWorkspace() error = %v", err)
	}

	opened, err := app.OpenWorkspace(workspacePath)
	if err != nil {
		t.Fatalf("OpenWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	if opened.Name != "Field Notes" {
		t.Fatalf("opened.Name = %q, want %q", opened.Name, "Field Notes")
	}
}

func TestStartupAllowsRuntimeFullHealthTimeout(t *testing.T) {
	app := NewApp()
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	healthURL := closed.URL + "/api/tags"
	closed.Close()

	remaining := make(chan time.Duration, 1)
	app.runtime = ai.NewRuntime(ai.RuntimeConfig{
		HealthCheckURL: healthURL,
		HTTPClient:     &http.Client{Timeout: 100 * time.Millisecond},
		Serve: func(ctx context.Context, _ *ai.Runtime) (ai.ProcessHandle, error) {
			deadline, ok := ctx.Deadline()
			if !ok {
				remaining <- 0
			} else {
				remaining <- time.Until(deadline)
			}
			return nil, io.ErrUnexpectedEOF
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	app.startup(context.Background())

	select {
	case got := <-remaining:
		if got < 29*time.Second {
			t.Fatalf("runtime startup deadline remaining = %v, want at least 29s", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("runtime startup did not reach process launch")
	}
}

func TestAppDialogMethodsRequireStartupContext(t *testing.T) {
	app := NewApp()

	if _, err := app.PickPDFImportFile(); err == nil {
		t.Fatal("PickPDFImportFile() error = nil, want startup context error")
	}
	if _, err := app.PickTXTImportFile(); err == nil {
		t.Fatal("PickTXTImportFile() error = nil, want startup context error")
	}
	if _, err := app.PickObsidianImportFolder(); err == nil {
		t.Fatal("PickObsidianImportFolder() error = nil, want startup context error")
	}
	vaultDir := t.TempDir()
	app.rememberPickedPath(vaultDir)
	if err := app.StartObsidianImport(vaultDir); err == nil {
		t.Fatal("StartObsidianImport() error = nil, want startup context error")
	}
	if _, err := app.StartSourceDocumentImport(); err == nil {
		t.Fatal("StartSourceDocumentImport() error = nil, want startup context error")
	}
	if _, err := app.PickWorkspaceFilesFolder(); err == nil {
		t.Fatal("PickWorkspaceFilesFolder() error = nil, want startup context error")
	}
}

func TestAppCreatesDefaultWorkspaceWithSelectedFilesDir(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	app := NewApp()
	filesDir := filepath.Join(t.TempDir(), "chosen-md-folder")
	app.rememberPickedPath(filesDir)

	created, err := app.CreateDefaultWorkspaceWithFilesDir("Field Notes", filesDir)
	if err != nil {
		t.Fatalf("CreateDefaultWorkspaceWithFilesDir() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	if created.Name != "Field Notes" {
		t.Fatalf("created.Name = %q, want %q", created.Name, "Field Notes")
	}
	if created.FilesPath != filesDir {
		t.Fatalf("created.FilesPath = %q, want %q", created.FilesPath, filesDir)
	}
}

func TestStartQuizUsesTheReconciledNoteFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)

	createdWS, err := app.CreateWorkspace(workspacePath, "Field Notes")
	if err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	note, err := app.CreateNote("Quiz", "Hi")
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(createdWS.FilesPath, note.SourcePath), []byte("Cells store extra energy for later use."), 0o600); err != nil {
		t.Fatalf("overwrite note file: %v", err)
	}

	started, err := app.StartQuiz(note.ID)
	if err != nil {
		t.Fatalf("StartQuiz() error = %v", err)
	}
	if len(started.Questions) != 1 || !strings.Contains(started.Questions[0].Prompt, "Cells") {
		t.Fatalf("questions = %+v, want a cloze of the vault file", started.Questions)
	}
}

func TestAppCreatesListsUpdatesAndDeletesNotes(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)

	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	created, err := app.CreateNote("Mitochondria", "ATP powers the cell.")
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	if created.ID == 0 {
		t.Fatal("CreateNote() returned zero ID")
	}

	summaries, err := app.ListNotes()
	if err != nil {
		t.Fatalf("ListNotes() error = %v", err)
	}
	if len(summaries) != 1 {
		t.Fatalf("len(summaries) = %d, want %d", len(summaries), 1)
	}
	if summaries[0].Title != "Mitochondria" {
		t.Fatalf("summaries[0].Title = %q, want %q", summaries[0].Title, "Mitochondria")
	}

	stored, err := app.GetNote(created.ID)
	if err != nil {
		t.Fatalf("GetNote() error = %v", err)
	}
	if stored.BodyMarkdown != "ATP powers the cell." {
		t.Fatalf("stored.BodyMarkdown = %q, want %q", stored.BodyMarkdown, "ATP powers the cell.")
	}

	saved, err := app.UpdateNoteWithHash(notes.SaveRequest{ID: created.ID, Title: "Mitochondria", BodyMarkdown: "ATP stores energy.", ExpectedContentHash: created.ContentHash})
	if err != nil {
		t.Fatalf("UpdateNoteWithHash() error = %v", err)
	}
	updated := saved.Note
	if updated.BodyMarkdown != "ATP stores energy." {
		t.Fatalf("updated.BodyMarkdown = %q, want %q", updated.BodyMarkdown, "ATP stores energy.")
	}

	batch, err := app.TrashNotes([]int64{created.ID})
	if err != nil {
		t.Fatalf("TrashNotes() error = %v", err)
	}
	remaining, err := app.ListNotes()
	if err != nil {
		t.Fatalf("ListNotes() after delete error = %v", err)
	}
	if len(remaining) != 0 {
		t.Fatalf("len(remaining) = %d, want %d", len(remaining), 0)
	}
	if _, err := app.DeleteFromTrashForever(batch.ItemIDs()); err != nil {
		t.Fatalf("DeleteFromTrashForever() error = %v", err)
	}
	if _, err := app.GetNote(created.ID); err == nil {
		t.Fatal("GetNote() error = nil after delete forever, want failure")
	}
}

func TestAppCreatesAndAttachesTagsToNotes(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)

	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	note, err := app.CreateNote("Mitochondria", "ATP powers the cell.")
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}
	tag, err := app.CreateTag("biology")
	if err != nil {
		t.Fatalf("CreateTag() error = %v", err)
	}
	if err := app.AttachTag(note.ID, tag.ID); err != nil {
		t.Fatalf("AttachTag() error = %v", err)
	}

	tagsForNote, err := app.ListTagsForNote(note.ID)
	if err != nil {
		t.Fatalf("ListTagsForNote() error = %v", err)
	}
	if len(tagsForNote) != 1 {
		t.Fatalf("len(tagsForNote) = %d, want %d", len(tagsForNote), 1)
	}
	if tagsForNote[0].Name != "biology" {
		t.Fatalf("tagsForNote[0].Name = %q, want %q", tagsForNote[0].Name, "biology")
	}

	if err := app.DetachTag(note.ID, tag.ID); err != nil {
		t.Fatalf("DetachTag() error = %v", err)
	}
	tagsForNote, err = app.ListTagsForNote(note.ID)
	if err != nil {
		t.Fatalf("ListTagsForNote() after detach error = %v", err)
	}
	if len(tagsForNote) != 0 {
		t.Fatalf("len(tagsForNote) after detach = %d, want %d", len(tagsForNote), 0)
	}
}

func TestAppImportsMarkdownFileIntoWorkspace(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)

	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	sourcePath := filepath.Join(t.TempDir(), "mitochondria.md")
	if err := os.WriteFile(sourcePath, []byte("# Mitochondria\n\nATP powers the cell."), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	app.rememberPickedPath(sourcePath)

	imported, err := app.ImportFile(sourcePath)
	if err != nil {
		t.Fatalf("ImportFile() error = %v", err)
	}
	if imported.Source != "markdown" {
		t.Fatalf("imported.Source = %q, want %q", imported.Source, "markdown")
	}
	if imported.Title != "Mitochondria" {
		t.Fatalf("imported.Title = %q, want %q", imported.Title, "Mitochondria")
	}

	summaries, err := app.ListNotes()
	if err != nil {
		t.Fatalf("ListNotes() error = %v", err)
	}
	if len(summaries) != 1 {
		t.Fatalf("len(summaries) = %d, want %d", len(summaries), 1)
	}
}

func TestOllamaReadyFalseOnFreshApp(t *testing.T) {
	app := NewApp()
	if app.OllamaReady() {
		t.Fatal("OllamaReady() = true on fresh app, want false before runtime start")
	}
}

func TestNewApp_configuresRAGEmbedder(t *testing.T) {
	app := NewApp()
	err := app.rag.EmbedNote(context.Background(), 1)
	if err == nil {
		t.Fatal("EmbedNote() error = nil, want workspace error")
	}
	if strings.Contains(err.Error(), "embedder not configured") {
		t.Fatalf("EmbedNote() = %v, embedder should be configured", err)
	}
}

func TestAppShutdownStopsRuntime(t *testing.T) {
	app := NewApp()
	app.shutdown(context.Background())
	if app.OllamaReady() {
		t.Fatal("OllamaReady() = true after shutdown")
	}
}

func TestAppLogsWorkspaceFailuresWithoutSensitiveDetails(t *testing.T) {
	var logs bytes.Buffer
	app := newApp(slog.New(slog.NewJSONHandler(&logs, nil)))
	workspacePath := filepath.Join(t.TempDir(), "private-study", "notes.sqlite3")
	workspaceName := "Julia Private Notes"

	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, workspaceName); err != nil {
		t.Fatalf("CreateWorkspace() setup error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	nestedPath := filepath.Join(workspacePath, "nested.sqlite3")
	app.rememberPickedPath(nestedPath)
	_, err := app.OpenWorkspace(nestedPath)
	if err == nil {
		t.Fatal("OpenWorkspace() error = nil, want failure")
	}

	output := logs.String()
	if !strings.Contains(output, `"msg":"workspace action failed"`) {
		t.Fatalf("logs = %s, want workspace failure entry", output)
	}
	if strings.Contains(output, workspacePath) {
		t.Fatalf("logs leaked workspace path: %s", output)
	}
	if strings.Contains(output, workspaceName) {
		t.Fatalf("logs leaked workspace name: %s", output)
	}
}

func TestAppImportSourceDocumentRejectsUnpickedPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")

	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	missing := filepath.Join(t.TempDir(), "missing.pdf")
	_, err := app.ImportSourceDocument(missing)
	if err == nil {
		t.Fatal("ImportSourceDocument() error = nil, want picker-approved rejection")
	}
	if !strings.Contains(err.Error(), "not picker-approved") {
		t.Fatalf("ImportSourceDocument() error = %v, want not picker-approved", err)
	}
}

func TestAppImportSourceDocumentRejectsExistingUnpickedFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")

	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	source := filepath.Join(t.TempDir(), "secret.pdf")
	if err := os.WriteFile(source, []byte("%PDF-1.4 unpicked"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	_, err := app.ImportSourceDocument(source)
	if err == nil {
		t.Fatal("ImportSourceDocument() error = nil, want picker-approved rejection")
	}
	if !strings.Contains(err.Error(), "not picker-approved") {
		t.Fatalf("ImportSourceDocument() error = %v, want not picker-approved", err)
	}
}

func TestAppSourceImportRejectsReplacedPickerFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Test"); err != nil {
		t.Fatal(err)
	}
	defer app.CloseWorkspace()
	source := filepath.Join(t.TempDir(), "chosen.pdf")
	if err := os.WriteFile(source, []byte("%PDF-1.4 approved"), 0600); err != nil {
		t.Fatal(err)
	}
	app.rememberPickedPath(source)
	replacement := filepath.Join(filepath.Dir(source), "replacement.pdf")
	if err := os.WriteFile(replacement, []byte("%PDF-1.4 replaced"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, source); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ImportSourceDocument(source); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("expected changed identity rejection before parsing; got %v", err)
	}
}

func TestAppImportSourceDocumentRejectsMissingAfterRemember(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")

	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	missing := filepath.Join(t.TempDir(), "missing.pdf")
	app.rememberPickedPath(missing)
	_, err := app.ImportSourceDocument(missing)
	if err == nil {
		t.Fatal("ImportSourceDocument() error = nil, want missing path failure")
	}
	if strings.Contains(err.Error(), "not picker-approved") {
		t.Fatalf("ImportSourceDocument() error = %v, want missing-file failure after picker approval", err)
	}
}

func TestAppImportSourceDocumentRejectsPickedSymlink(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")

	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	outside := filepath.Join(t.TempDir(), "outside.pdf")
	if err := os.WriteFile(outside, []byte("%PDF-1.4 outside"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	symlinkPath := filepath.Join(t.TempDir(), "escaped.pdf")
	if err := os.Symlink(outside, symlinkPath); err != nil {
		t.Skip("symlink not supported on this platform")
	}

	app.rememberPickedPath(symlinkPath)
	_, err := app.ImportSourceDocument(symlinkPath)
	if err == nil {
		t.Fatal("ImportSourceDocument() error = nil, want symlink rejection")
	}
	if strings.Contains(err.Error(), "not picker-approved") {
		t.Fatalf("ImportSourceDocument() error = %v, want validateSourcePath symlink rejection", err)
	}
}

func TestAppSelectedChatModelRoundTrip(t *testing.T) {
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	got, err := app.SelectedChatModel()
	if err != nil {
		t.Fatalf("SelectedChatModel() error = %v", err)
	}
	if want := app.RecommendedChatModel(); got != want {
		t.Fatalf("SelectedChatModel() = %q, want recommended %q", got, want)
	}

	if err := app.SetSelectedChatModel("qwen3:4b"); err != nil {
		t.Fatalf("SetSelectedChatModel(qwen3:4b) error = %v", err)
	}
	got, err = app.SelectedChatModel()
	if err != nil {
		t.Fatalf("SelectedChatModel() after set error = %v", err)
	}
	if got != "qwen3:4b" {
		t.Fatalf("SelectedChatModel() = %q, want qwen3:4b", got)
	}

	if err := app.SetSelectedChatModel("model.gguf"); err == nil {
		t.Fatal("SetSelectedChatModel(model.gguf) error = nil, want rejection")
	}
	got, err = app.SelectedChatModel()
	if err != nil {
		t.Fatalf("SelectedChatModel() after reject error = %v", err)
	}
	if got != "qwen3:4b" {
		t.Fatalf("rejected set must keep previous model, got %q", got)
	}

	choices := app.ListChatModelChoices()
	if len(choices) == 0 {
		t.Fatal("ListChatModelChoices() is empty")
	}
	found := false
	for _, choice := range choices {
		if choice.ID == "qwen3:4b" {
			found = true
		}
	}
	if !found {
		t.Fatalf("ListChatModelChoices() missing qwen3:4b: %+v", choices)
	}

	downloads := app.ListDownloadableModels()
	if len(downloads) == 0 {
		t.Fatal("ListDownloadableModels() is empty")
	}
	foundEmbed := false
	for _, model := range downloads {
		if model.ID == ai.EmbedModel {
			foundEmbed = true
		}
	}
	if !foundEmbed {
		t.Fatalf("ListDownloadableModels() missing embed: %+v", downloads)
	}

	if _, err := app.StartModelPull("model.gguf"); err == nil {
		t.Fatal("StartModelPull(model.gguf) error = nil, want rejection")
	}
}

func TestStartModelPull_startsRuntimeAndPullsOverHTTP(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	var pulled atomic.Bool
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/tags":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/pull":
			pulled.Store(true)
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = w.Write([]byte("{\"status\":\"success\"}\n"))
		default:
			http.NotFound(w, r)
		}
	}))

	app.runtime = ai.NewRuntime(ai.RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		Serve: func(context.Context, *ai.Runtime) (ai.ProcessHandle, error) {
			t.Error("should reuse existing Ollama HTTP server")
			return nil, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	job, err := app.StartModelPull("qwen3:4b")
	if err != nil {
		t.Fatalf("StartModelPull() error = %v", err)
	}
	if job == "" {
		t.Fatal("StartModelPull() job id is empty")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if pulled.Load() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("HTTP POST /api/pull was not called")
}

func TestStartModelPull_rejectsWhenRuntimeCannotStart(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	healthURL := closed.URL + "/api/tags"
	closed.Close()

	var events []map[string]any
	var eventsMu sync.Mutex
	app.models = ai.NewModelManager(slog.New(slog.NewTextHandler(io.Discard, nil)), func(event string, payload map[string]any) {
		if event != "model:pull" {
			return
		}
		eventsMu.Lock()
		events = append(events, payload)
		eventsMu.Unlock()
	})
	app.runtime = ai.NewRuntime(ai.RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: healthURL,
		HTTPClient:     &http.Client{Timeout: 200 * time.Millisecond},
		Serve: func(context.Context, *ai.Runtime) (ai.ProcessHandle, error) {
			return nil, io.ErrUnexpectedEOF
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	job, err := app.StartModelPull("qwen3:4b")
	if err != nil {
		t.Fatalf("StartModelPull() error = %v", err)
	}
	if job == "" {
		t.Fatal("StartModelPull() job id is empty")
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		eventsMu.Lock()
		for _, payload := range events {
			if payload["status"] == "error" {
				eventsMu.Unlock()
				return
			}
		}
		eventsMu.Unlock()
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("StartModelPull() never reported a runtime start failure")
}

func TestStartModelPull_survivesWorkspaceClose(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}

	release := make(chan struct{})
	var pulled atomic.Bool
	srv := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/tags":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string][]any{"models": {}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/pull":
			<-release
			pulled.Store(true)
			w.Header().Set("Content-Type", "application/x-ndjson")
			_, _ = w.Write([]byte("{\"status\":\"success\"}\n"))
		default:
			http.NotFound(w, r)
		}
	}))

	app.runtime = ai.NewRuntime(ai.RuntimeConfig{
		Host:           "127.0.0.1:11434",
		HealthCheckURL: srv.URL + "/api/tags",
		HTTPClient:     srv.Client(),
		Serve: func(context.Context, *ai.Runtime) (ai.ProcessHandle, error) {
			t.Error("should reuse existing Ollama HTTP server")
			return nil, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if _, err := app.StartModelPull("qwen3:4b"); err != nil {
		t.Fatalf("StartModelPull() error = %v", err)
	}
	if err := app.CloseWorkspace(); err != nil {
		t.Fatalf("CloseWorkspace() error = %v", err)
	}
	close(release)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if pulled.Load() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("model pull was canceled by CloseWorkspace")
}

func TestAppExportAnkiApkgRejectsUnpickedPath(t *testing.T) {
	app := NewApp()
	dest := filepath.Join(t.TempDir(), "deck.apkg")
	err := app.ExportAnkiApkg(1, dest)
	if err == nil {
		t.Fatal("ExportAnkiApkg() error = nil, want picker-approval rejection")
	}
	if !strings.Contains(err.Error(), "picker") {
		t.Fatalf("ExportAnkiApkg() error = %v, want picker-approval rejection", err)
	}
}

// Return another workspace on the next lookup, modeling a switch between read and write.
type quizSwitchingWorkspaceProvider struct {
	first, next *workspace.Workspace
	calls       int
}

func (p *quizSwitchingWorkspaceProvider) Current() (*workspace.Workspace, error) {
	p.calls++
	if p.calls == 1 {
		return p.first, nil
	}
	return p.next, nil
}

func TestStartQuizKeepsTheWorkspaceUsedForTheNote(t *testing.T) {
	first, next := dbtest.NewWorkspace(t), dbtest.NewWorkspace(t)
	original, err := notes.NewService(&quizSwitchingWorkspaceProvider{first: first.Workspace}).Create("Original", "Plants use photosynthesis")
	if err != nil {
		t.Fatal(err)
	}
	other, err := notes.NewService(&quizSwitchingWorkspaceProvider{first: next.Workspace}).Create("Unrelated", "Cells store energy")
	if err != nil {
		t.Fatal(err)
	}
	if original.ID != other.ID {
		t.Fatal("fixture needs overlapping note IDs")
	}
	provider := &quizSwitchingWorkspaceProvider{first: first.Workspace, next: next.Workspace}
	app := &App{notes: notes.NewService(provider), quizzes: quizzes.NewService(provider)}
	result, err := app.StartQuiz(original.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Questions) != 1 || result.Questions[0].Answer != "photosynthesis" {
		t.Fatalf("quiz = %+v", result)
	}
	for _, check := range []struct {
		ws   *workspace.Workspace
		want int
	}{{first.Workspace, 1}, {next.Workspace, 0}} {
		var count int
		if err := check.ws.DB().QueryRow("SELECT COUNT(*) FROM quiz_attempts").Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != check.want {
			t.Fatalf("attempts = %d, want %d in workspace %p", count, check.want, check.ws)
		}
	}
	if provider.calls != 1 {
		t.Fatalf("resolved current workspace %d times, want once", provider.calls)
	}
}

func TestFinishExportDoesNotEmitProgressOnFailure(t *testing.T) {
	emitted := false
	wantErr := errors.New("disk full")

	_, err := finishExport("note.txt", wantErr, func(int, int, string) {
		emitted = true
	})

	if !errors.Is(err, wantErr) {
		t.Fatalf("finishExport() error = %v, want %v", err, wantErr)
	}
	if emitted {
		t.Fatal("finishExport() emitted progress for a failed export")
	}
}

func TestFinishExportEmitsProgressOnSuccess(t *testing.T) {
	var label string

	message, err := finishExport("folder/note.txt", nil, func(_, _ int, got string) {
		label = got
	})

	if err != nil {
		t.Fatalf("finishExport() error = %v", err)
	}
	if label != "note.txt" {
		t.Fatalf("progress label = %q, want %q", label, "note.txt")
	}
	if message != "exported note.txt" {
		t.Fatalf("message = %q, want %q", message, "exported note.txt")
	}
}

type stalledCompleter struct {
	started chan context.Context
	release chan struct{}
}

func (c *stalledCompleter) Complete(ctx context.Context, _, _, _ string) (string, error) {
	c.started <- ctx
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-c.release:
		return "", errors.New("test cleanup")
	}
}

func (c *stalledCompleter) Converse(ctx context.Context, modelID string, conv ai.Conversation, _ func(string)) (string, error) {
	return c.Complete(ctx, modelID, conv.Instructions, conv.Document)
}

func TestAIBindingsDeadlineAndLifecycleCancellation(t *testing.T) {
	actions := []struct {
		name string
		run  func(*App, int64) error
	}{
		{"summary", func(a *App, id int64) error { _, err := a.GenerateNoteSummary(id, "gemma3:4b"); return err }},
		{"summarize selection", func(a *App, id int64) error {
			_, err := a.SummarizeSelection(id, "gemma3:4b", "private selection")
			return err
		}},
		{"explain selection", func(a *App, id int64) error {
			_, err := a.ExplainSelection(id, "gemma3:4b", "private selection")
			return err
		}},
		{"draft flashcards", func(a *App, id int64) error { _, err := a.DraftFlashcards(id, "gemma3:4b", "private note"); return err }},
	}
	for _, action := range actions {
		for _, shutdown := range []bool{false, true} {
			lifecycle := "workspace close"
			if shutdown {
				lifecycle = "app shutdown"
			}
			t.Run(action.name+"/"+lifecycle, func(t *testing.T) {
				t.Setenv("XDG_CONFIG_HOME", t.TempDir())
				a := NewApp()
				path := t.TempDir() + "/workspace.sqlite3"
				a.rememberPickedPath(path)
				if _, err := a.CreateWorkspace(path, "Test"); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = a.CloseWorkspace() })
				note, err := a.CreateNote("Test", "private body")
				if err != nil {
					t.Fatal(err)
				}
				completer := &stalledCompleter{started: make(chan context.Context, 1), release: make(chan struct{})}
				defer close(completer.release)
				a.aiStudy = appinfra.NewAIStudy(a.ops,
					summaries.NewService(a.workspaces, a.notes, completer, nil),
					studyactions.NewService(a.workspaces, a.notes, completer, nil), nil)
				done := make(chan error, 1)
				go func() { done <- action.run(a, note.ID) }()
				var ctx context.Context
				select {
				case ctx = <-completer.started:
				case <-time.After(time.Second):
					t.Fatal("binding did not call completer")
				}
				if _, ok := ctx.Deadline(); !ok {
					t.Error("AI request has no deadline")
				}
				if shutdown {
					a.shutdown(context.Background())
				} else if err := a.CloseWorkspace(); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-done:
					if !errors.Is(err, context.Canceled) {
						t.Errorf("error = %v, want context.Canceled", err)
					}
				case <-time.After(200 * time.Millisecond):
					t.Error("AI binding did not settle after lifecycle cancellation")
				}
			})
		}
	}
}

func TestGeneralChatStopsWhenWorkspaceCloses(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := NewApp()
	path := t.TempDir() + "/workspace.sqlite3"
	a.rememberPickedPath(path)
	if _, err := a.CreateWorkspace(path, "Test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.CloseWorkspace() })

	completer := &stalledCompleter{started: make(chan context.Context, 1), release: make(chan struct{})}
	defer close(completer.release)
	service := generalchat.NewService(a.workspaces, nil, completer, nil)
	service.SetJobStarter(a.ops)
	a.generalchat = service

	if _, err := a.StartGeneralChat("gemma3:4b", generalchat.ModeAsk, "What is ATP?"); err != nil {
		t.Fatal(err)
	}

	var requestCtx context.Context
	select {
	case requestCtx = <-completer.started:
	case <-time.After(time.Second):
		t.Fatal("general chat did not call completer")
	}
	if _, ok := requestCtx.Deadline(); !ok {
		t.Fatal("general chat request has no deadline")
	}

	if err := a.CloseWorkspace(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-requestCtx.Done():
		if !errors.Is(requestCtx.Err(), context.Canceled) {
			t.Fatalf("request context error = %v, want context.Canceled", requestCtx.Err())
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("general chat request survived workspace close")
	}

	if _, err := a.OpenWorkspace(path); err != nil {
		t.Fatal(err)
	}
	messages, err := a.ListGeneralChatMessages()
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 0 {
		t.Fatalf("messages after canceled request = %d, want 0", len(messages))
	}
}

func TestPickedPathHelpersAreUnexported(t *testing.T) {
	typ := reflect.TypeOf(&App{})
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		if name == "RememberPickedPath" || name == "RequirePickedPath" || name == "RequirePickedWorkspacePath" {
			t.Fatalf("%s is exported and would become a Wails binding", name)
		}
	}
}

func TestImportFileRejectsPathNotChosenByPicker(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	app := NewApp()
	workspacePath := filepath.Join(t.TempDir(), "notes.sqlite3")
	app.rememberPickedPath(workspacePath)
	if _, err := app.CreateWorkspace(workspacePath, "Field Notes"); err != nil {
		t.Fatalf("CreateWorkspace() error = %v", err)
	}
	t.Cleanup(func() {
		if err := app.CloseWorkspace(); err != nil {
			t.Fatalf("CloseWorkspace() cleanup error = %v", err)
		}
	})

	sourcePath := filepath.Join(t.TempDir(), "sneaky.md")
	if err := os.WriteFile(sourcePath, []byte("# Sneaky"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	if _, err := app.ImportFile(sourcePath); err == nil {
		t.Fatal("ImportFile() error = nil, want picker-approval rejection")
	}
}

func TestStartJobsDoNotRememberPickerPathsReturnedOnlyToClosures(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "app.go", nil, 0)
	if err != nil {
		t.Fatalf("parse app.go: %v", err)
	}

	mustNotRemember := map[string]struct{}{
		"StartImport":               {},
		"StartExport":               {},
		"StartSourceDocumentImport": {},
	}
	found := make(map[string]bool, len(mustNotRemember))

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name == nil {
			return true
		}
		if _, watch := mustNotRemember[fn.Name.Name]; !watch {
			return true
		}
		found[fn.Name.Name] = true
		ast.Inspect(fn, func(inner ast.Node) bool {
			call, ok := inner.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel == nil {
				return true
			}
			if sel.Sel.Name == "rememberPickedPath" || sel.Sel.Name == "rememberPickedResult" {
				t.Errorf("%s must not remember picker paths that stay in a Go closure; XSS could reuse them after the job", fn.Name.Name)
			}
			return true
		})
		return true
	})

	for name := range mustNotRemember {
		if !found[name] {
			t.Errorf("did not find %s in app.go", name)
		}
	}
}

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

func newWorkspaceApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	app := NewApp()
	if _, err := app.CreateDefaultWorkspace("Field Notes"); err != nil {
		t.Fatalf("CreateDefaultWorkspace() error = %v", err)
	}
	t.Cleanup(func() { _ = app.CloseWorkspace() })
	return app
}

func TestImportDialogMethodsRejectPathsThePickerDidNotReturn(t *testing.T) {
	app := newWorkspaceApp(t)
	folder := t.TempDir()
	file := filepath.Join(folder, "note.md")
	if err := os.WriteFile(file, []byte("body"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := app.ScanImportFolder(folder); err == nil {
		t.Error("ScanImportFolder() accepted an unpicked folder")
	}
	if _, err := app.StartFolderImport(folder, "single"); err == nil {
		t.Error("StartFolderImport() accepted an unpicked folder")
	}
	if _, err := app.InspectPDFImport(file); err == nil {
		t.Error("InspectPDFImport() accepted an unpicked file")
	}
	if _, err := app.ImportFileToNotebook(file, ""); err == nil {
		t.Error("ImportFileToNotebook() accepted an unpicked file")
	}
	if _, err := app.ImportPDFToNotebook(file, ""); err == nil {
		t.Error("ImportPDFToNotebook() accepted an unpicked file")
	}
	shelf, err := app.ListNotebooks()
	if err != nil {
		t.Fatalf("ListNotebooks() error = %v", err)
	}
	if len(shelf) != 1 || shelf[0].NoteCount != 0 {
		t.Fatalf("a rejected call imported something: %+v", shelf)
	}
}

func TestAPickedFolderIsScannedThenImportedAsANotebook(t *testing.T) {
	app := newWorkspaceApp(t)
	vault := filepath.Join(t.TempDir(), "University")
	if err := os.MkdirAll(filepath.Join(vault, "Biology"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vault, "Biology", "Cells.md"), []byte("cells"), 0o600); err != nil {
		t.Fatal(err)
	}
	app.rememberPickedPath(vault)

	plan, err := app.ScanImportFolder(vault)
	if err != nil {
		t.Fatalf("ScanImportFolder() error = %v", err)
	}
	if plan.Notes != 1 || plan.Single.Name != "University" {
		t.Fatalf("plan = %+v", plan)
	}
	// Scanning keeps the picker approval, so the import that follows works.
	jobID, err := app.StartFolderImport(vault, "single")
	if err != nil {
		t.Fatalf("StartFolderImport() error = %v", err)
	}
	var outcome appinfra.FolderImportOutcome
	deadline := time.Now().Add(5 * time.Second)
	for {
		outcome, err = app.FolderImportResult(jobID)
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("FolderImportResult() error = %v", err)
	}
	if outcome.Status != appinfra.FolderImportDone || outcome.Imported != 1 {
		t.Fatalf("outcome = %+v", outcome)
	}
	// The approval is used up: the same path cannot be imported again unasked.
	if _, err := app.StartFolderImport(vault, "single"); err == nil {
		t.Fatal("StartFolderImport() reused a consumed approval")
	}
	shelf, _ := app.ListNotebooks()
	if shelf[0].Name != "University" || len(shelf[0].Sections) != 1 || shelf[0].Sections[0].Name != "Biology" {
		t.Fatalf("shelf = %+v", shelf)
	}
}

func TestNotebookMethodsForwardToTheService(t *testing.T) {
	app := newWorkspaceApp(t)

	created, err := app.CreateNotebook("Biology", "moss")
	if err != nil {
		t.Fatalf("CreateNotebook() error = %v", err)
	}
	if name, _ := app.AvailableNotebookName("Biology"); name != "Biology 2" {
		t.Fatalf("AvailableNotebookName() = %q, want Biology 2", name)
	}
	if err := app.CreateNotebookSection(created.Name, "Cells"); err != nil {
		t.Fatalf("CreateNotebookSection() error = %v", err)
	}
	note, err := app.CreateNoteInNotebook("Biology", "Cells", "Untitled", "")
	if err != nil {
		t.Fatalf("CreateNoteInNotebook() error = %v", err)
	}
	if err := app.SetNotebookFavorite("Biology", true); err != nil {
		t.Fatalf("SetNotebookFavorite() error = %v", err)
	}
	if err := app.SetNotebookColor("Biology", "slate"); err != nil {
		t.Fatalf("SetNotebookColor() error = %v", err)
	}
	renamed, err := app.RenameNotebook("Biology", "Life science")
	if err != nil {
		t.Fatalf("RenameNotebook() error = %v", err)
	}
	if !renamed.Favorite || renamed.Color != "slate" || renamed.NoteCount != 1 {
		t.Fatalf("renamed = %+v", renamed)
	}
	moved, err := app.MoveNoteToNotebook(note.ID, "", "")
	if err != nil {
		t.Fatalf("MoveNoteToNotebook() error = %v", err)
	}
	if notebook, _ := notebooks.Placement(moved.SourcePath); notebook != "" {
		t.Fatalf("note should be loose: %q", moved.SourcePath)
	}
	batch, err := app.MoveNotesToNotebook([]int64{note.ID}, "Life science", "Cells")
	if err != nil {
		t.Fatalf("MoveNotesToNotebook() error = %v", err)
	}
	if _, err := app.UndoMoveNotes(batch); err != nil {
		t.Fatalf("UndoMoveNotes() error = %v", err)
	}
	if _, err := app.TrashNotebook("Life science"); err != nil {
		t.Fatalf("TrashNotebook() error = %v", err)
	}
	if _, err := app.ExportNotebook("Ghost"); err == nil {
		t.Fatal("ExportNotebook(missing) error = nil")
	}
}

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

func TestAppForwardsQuizArtifactMethods(t *testing.T) {
	app := newWorkspaceApp(t)
	note, err := app.CreateNote("Cells", "Mitochondria make ATP.")
	if err != nil {
		t.Fatal(err)
	}
	quiz, err := app.CreateQuiz(note.ID, "ATP")
	if err != nil {
		t.Fatalf("CreateQuiz() error = %v", err)
	}
	item, err := app.AddQuizItem(quiz.ID, quizzes.ItemInput{Type: quizzes.ItemMultipleChoice, Prompt: "Which organelle makes ATP?", Alternatives: []quizzes.Alternative{{Text: "Nucleus"}, {Text: "Mitochondria", Correct: true}}})
	if err != nil {
		t.Fatalf("AddQuizItem() error = %v", err)
	}
	if _, err := app.UpdateQuizItem(item.ID, quizzes.ItemInput{Type: quizzes.ItemTyped, Prompt: "What makes ATP?", Answer: "Mitochondria"}); err != nil {
		t.Fatalf("UpdateQuizItem() error = %v", err)
	}
	if err := app.ReorderQuizItems(quiz.ID, []int64{item.ID}); err != nil {
		t.Fatalf("ReorderQuizItems() error = %v", err)
	}
	if _, err := app.RenameQuiz(quiz.ID, "Cell energy"); err != nil {
		t.Fatalf("RenameQuiz() error = %v", err)
	}
	view, err := app.StartQuizAttempt(quiz.ID)
	if err != nil {
		t.Fatalf("StartQuizAttempt() error = %v", err)
	}
	answered, err := app.SubmitQuizAnswer(view.Attempt.ID, view.Questions[0].ID, "mitochondria")
	if err != nil || !answered.Correct {
		t.Fatalf("SubmitQuizAnswer() = %+v, %v", answered, err)
	}
	if _, err := app.SubmitQuizChoice(view.Attempt.ID, view.Questions[0].ID, 0); err == nil {
		t.Fatal("SubmitQuizChoice() accepted a typed question")
	}
	if _, err := app.CompleteQuiz(view.Attempt.ID); err != nil {
		t.Fatalf("CompleteQuiz() error = %v", err)
	}
	if attempts, err := app.ListQuizAttemptsForQuiz(quiz.ID); err != nil || len(attempts) != 1 {
		t.Fatalf("ListQuizAttemptsForQuiz() = %+v, %v", attempts, err)
	}
	if attempt, err := app.GetQuizAttempt(view.Attempt.ID); err != nil || attempt.Score != 1 {
		t.Fatalf("GetQuizAttempt() = %+v, %v", attempt, err)
	}
	list, err := app.ListQuizzes(note.ID)
	if err != nil || len(list) != 1 || list[0].Title != "Cell energy" {
		t.Fatalf("ListQuizzes() = %+v, %v", list, err)
	}
	if got, err := app.GetQuiz(quiz.ID); err != nil || len(got.Items) != 1 {
		t.Fatalf("GetQuiz() = %+v, %v", got, err)
	}
	if err := app.DeleteQuizItem(item.ID); err != nil {
		t.Fatalf("DeleteQuizItem() error = %v", err)
	}
	if err := app.DeleteQuiz(quiz.ID); err != nil {
		t.Fatalf("DeleteQuiz() error = %v", err)
	}
	if _, err := app.GetQuizDraft(quiz.ID); err == nil {
		t.Fatal("GetQuizDraft() found a deleted quiz")
	}
	if err := app.DismissQuizDraft(quiz.ID); err != nil {
		t.Fatalf("DismissQuizDraft() error = %v", err)
	}
	if _, err := app.ConfirmQuizDraft(quiz.ID); err == nil {
		t.Fatal("ConfirmQuizDraft() saved a deleted quiz")
	}
}

func TestAppQuizGenerationNeedsTheENEMModelForENEMQuizzes(t *testing.T) {
	app := newWorkspaceApp(t)
	note, err := app.CreateNote("Cells", "Mitochondria make ATP.")
	if err != nil {
		t.Fatal(err)
	}
	if status := app.QuizGenerationStatus(); status.ENEMAvailable || status.ENEMMessage == "" {
		t.Fatalf("QuizGenerationStatus() = %+v, want ENEM unavailable without the model", status)
	}
	if _, err := app.StartQuizGeneration(quizgen.Request{NoteID: note.ID, ModelID: "gemma3:4b", Kind: quizzes.KindENEM}); err == nil {
		t.Fatal("StartQuizGeneration(enem) started without the ENEM model")
	}
	if _, err := app.StartQuizGeneration(quizgen.Request{NoteID: note.ID, ModelID: "bad model!"}); err == nil {
		t.Fatal("StartQuizGeneration() accepted an invalid model id")
	}
}

func TestTrashMethodsForwardToTheService(t *testing.T) {
	app := newWorkspaceApp(t)
	if _, err := app.CreateNotebook("Biology", "moss"); err != nil {
		t.Fatalf("CreateNotebook() error = %v", err)
	}
	note, err := app.CreateNoteInNotebook("Biology", "", "Cells", "body")
	if err != nil {
		t.Fatalf("CreateNoteInNotebook() error = %v", err)
	}
	loose, err := app.CreateNote("Loose", "body")
	if err != nil {
		t.Fatalf("CreateNote() error = %v", err)
	}

	notebook, err := app.TrashNotebook("Biology")
	if err != nil {
		t.Fatalf("TrashNotebook() error = %v", err)
	}
	batch, err := app.TrashNotes([]int64{loose.ID})
	if err != nil {
		t.Fatalf("TrashNotes() error = %v", err)
	}
	items, err := app.ListTrash()
	if err != nil || len(items) != 2 {
		t.Fatalf("ListTrash() = %+v, %v, want two items", items, err)
	}
	if items[0].PurgeAt == "" || items[0].TrashedAt == "" {
		t.Fatalf("item dates missing: %+v", items[0])
	}

	restored, err := app.RestoreFromTrash([]int64{notebook.ID})
	if err != nil || len(restored) != 1 || restored[0].Notebook != "Biology" {
		t.Fatalf("RestoreFromTrash() = %+v, %v", restored, err)
	}
	if got, _ := app.GetNote(note.ID); got.SourcePath == "" {
		t.Fatalf("restored note has no file: %+v", got)
	}
	if deleted, err := app.DeleteFromTrashForever(batch.ItemIDs()); err != nil || deleted != 1 {
		t.Fatalf("DeleteFromTrashForever() = %d, %v", deleted, err)
	}
	if emptied, err := app.EmptyTrash(); err != nil || emptied != 0 {
		t.Fatalf("EmptyTrash() = %d, %v", emptied, err)
	}
}

// The trash purge runs in the background on the open workspace's database.
// Closing or switching the workspace must wait for it: sql.DB.Close does not
// wait for a query in flight, and that late connection, closing on its own,
// locks the WAL file while the next opening runs its integrity check.
func TestWorkspaceChangesWaitForTheBackgroundTrashPurge(t *testing.T) {
	for _, change := range []struct {
		name string
		run  func(*App) error
	}{
		{"close", func(app *App) error { return app.CloseWorkspace() }},
		{"reopen", func(app *App) error { _, err := app.OpenDefaultWorkspace(); return err }},
	} {
		t.Run(change.name, func(t *testing.T) {
			app := newWorkspaceApp(t)
			app.purges.Wait()
			started, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			app.purgeExpired = func() (int, error) {
				once.Do(func() { close(started) })
				<-release
				return 0, nil
			}
			app.purgeTrashInBackground()
			<-started

			done := make(chan error, 1)
			go func() { done <- change.run(app) }()
			select {
			case err := <-done:
				t.Fatalf("%s returned (err=%v) while the trash purge was still running", change.name, err)
			case <-time.After(50 * time.Millisecond):
			}
			close(release)
			if err := <-done; err != nil {
				t.Fatal(err)
			}
		})
	}
}
