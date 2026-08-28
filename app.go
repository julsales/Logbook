package main

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"logbook/internal/ai"
	appinfra "logbook/internal/app"
	"logbook/internal/chat"
	"logbook/internal/export"
	"logbook/internal/flashcards"
	"logbook/internal/generalchat"
	"logbook/internal/ingest"
	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/quizzes"
	"logbook/internal/rag"
	"logbook/internal/review"
	"logbook/internal/sourcedocs"
	"logbook/internal/studyactions"
	"logbook/internal/summaries"
	"logbook/internal/tags"
	"logbook/internal/workspace"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx          context.Context
	chat         *chat.Service
	export       *export.Service
	flashcards   *flashcards.Service
	generalchat  *generalchat.Service
	ingest       *ingest.Service
	logger       *slog.Logger
	notes        *notes.Service
	ops          *appinfra.Operations
	pickedMu     sync.Mutex
	pickedPaths  map[string]struct{}
	quizzes      *quizzes.Service
	rag          *rag.Service
	review       *review.Service
	runtime      *ai.Runtime
	sourcedocs   *sourcedocs.Service
	studyactions *studyactions.Service
	summaries    *summaries.Service
	tags         *tags.Service
	watcher      *notes.Watcher
	workspaces   *workspace.Service
}

// NewApp creates a new App application struct
func NewApp() *App {
	return newApp(slog.Default())
}

func newApp(logger *slog.Logger) *App {
	if logger == nil {
		logger = slog.Default()
	}

	workspaces := workspace.NewService(logger)
	noteService := notes.NewService(workspaces)
	reviewService := review.NewService(workspaces)
	flashcardService := flashcards.NewService(workspaces, reviewService)
	completer := &ai.ChatClient{Logger: logger}
	chatService := chat.NewService(workspaces, noteService, chat.ChatClientAdapter{Client: completer}, logger)
	quizService := quizzes.NewService(workspaces)
	ragService := rag.NewService(workspaces, logger)
	generalChatService := generalchat.NewService(workspaces, ragService, chat.ChatClientAdapter{Client: completer}, logger)
	studyactionsService := studyactions.NewService(workspaces, noteService, completer, logger)
	appDataRoot, err := platform.AppDataPath()
	if err != nil {
		appDataRoot = ""
	}
	app := &App{
		chat:         chatService,
		export:       export.NewService(noteService, workspaces, flashcardService),
		flashcards:   flashcardService,
		generalchat:  generalChatService,
		ingest:       ingest.NewService(noteService, workspaces),
		logger:       logger,
		notes:        noteService,
		pickedPaths:  make(map[string]struct{}),
		quizzes:      quizService,
		rag:          ragService,
		review:       reviewService,
		runtime:      ai.NewDefaultRuntime(appDataRoot, logger),
		sourcedocs:   sourcedocs.NewService(workspaces, logger),
		studyactions: studyactionsService,
		summaries:    summaries.NewService(workspaces, noteService, completer, logger),
		tags:         tags.NewService(workspaces),
		workspaces:   workspaces,
	}
	chatService.SetStudyTools(studyactionsService, flashcardService, quizService)
	chatService.SetEmit(func(event string, payload any) {
		app.emitEvent(event, payload)
	})
	generalChatService.SetEmit(func(event string, payload any) {
		app.emitEvent(event, payload)
	})
	app.ops = appinfra.NewOperations(func(event string, payload appinfra.OperationEvent) {
		app.emitEvent(event, payload)
	})
	app.watcher = notes.NewWatcher(noteService, app.emitEvent, logger)
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.logger.Info("app started")
	if a.runtime == nil {
		return
	}
	go func() {
		startCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := a.runtime.Start(startCtx); err != nil {
			a.logger.Warn("ollama runtime start deferred")
		}
	}()
}

func (a *App) shutdown(ctx context.Context) {
	if a.ops != nil {
		a.ops.CancelAllAndWait()
		a.ops.SetWorkspace("")
	}
	if a.watcher != nil {
		a.watcher.Stop()
	}
	if a.runtime != nil {
		_ = a.runtime.Shutdown(ctx)
	}
	_ = a.workspaces.Close()
	a.logger.Info("app stopped")
}

func (a *App) emitEvent(event string, payload any) {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, event, payload)
}

func (a *App) startWatcher(metadata workspace.WorkspaceMetadata) {
	if a.ops != nil {
		a.ops.CancelAllAndWait()
		a.ops.SetWorkspace(metadata.Path)
	}
	if a.watcher == nil {
		return
	}
	a.watcher.Stop()
	if err := a.watcher.Start(metadata.FilesPath, metadata.Path); err != nil {
		a.logger.Warn("start reconciliation watcher", "error", err.Error())
	}
}

func (a *App) CancelOperation(jobID string) {
	if a.ops != nil {
		a.ops.Cancel(jobID)
	}
}

func (a *App) LogFilePath() (string, error) {
	return appinfra.LogPath()
}

func (a *App) DefaultWorkspacePath() (string, error) {
	return workspace.DefaultWorkspacePath()
}

func (a *App) CreateDefaultWorkspace(name string) (workspace.WorkspaceMetadata, error) {
	metadata, err := a.workspaces.CreateDefaultWorkspace(name)
	if err != nil {
		return metadata, err
	}
	a.startWatcher(metadata)
	return metadata, nil
}

func (a *App) CreateDefaultWorkspaceWithFilesDir(name string, filesDir string) (workspace.WorkspaceMetadata, error) {
	if err := a.requirePickedPath(filesDir); err != nil {
		return workspace.WorkspaceMetadata{}, err
	}
	metadata, err := a.workspaces.CreateDefaultWorkspaceWithFilesDir(name, filesDir)
	if err != nil {
		return metadata, err
	}
	a.startWatcher(metadata)
	return metadata, nil
}

func (a *App) OpenDefaultWorkspace() (workspace.WorkspaceMetadata, error) {
	metadata, err := a.workspaces.OpenDefaultWorkspace()
	if err != nil {
		return metadata, err
	}
	a.startWatcher(metadata)
	return metadata, nil
}

func (a *App) CreateWorkspace(path string, name string) (workspace.WorkspaceMetadata, error) {
	if err := a.requirePickedPath(path); err != nil {
		return workspace.WorkspaceMetadata{}, err
	}
	metadata, err := a.workspaces.CreateWorkspace(path, name)
	if err != nil {
		return metadata, err
	}
	a.startWatcher(metadata)
	return metadata, nil
}

func (a *App) OpenWorkspace(path string) (workspace.WorkspaceMetadata, error) {
	if err := a.requirePickedPath(path); err != nil {
		return workspace.WorkspaceMetadata{}, err
	}
	metadata, err := a.workspaces.OpenWorkspace(path)
	if err != nil {
		return metadata, err
	}
	a.startWatcher(metadata)
	return metadata, nil
}

func (a *App) CloseWorkspace() error {
	if a.ops != nil {
		a.ops.CancelAllAndWait()
		a.ops.SetWorkspace("")
	}
	if a.watcher != nil {
		a.watcher.Stop()
	}
	return a.workspaces.Close()
}

func (a *App) CreateNote(title string, bodyMarkdown string) (notes.Note, error) {
	return a.notes.Create(title, bodyMarkdown)
}

func (a *App) GetNote(id int64) (notes.Note, error) {
	return a.notes.Get(id)
}

func (a *App) UpdateNoteWithHash(req notes.SaveRequest) (notes.SaveResult, error) {
	return a.notes.UpdateWithHash(req)
}

func (a *App) GetRecoverySnapshot(snapshotID string) (notes.RecoverySnapshot, error) {
	return a.notes.GetRecoverySnapshot(snapshotID)
}

func (a *App) DeleteNote(id int64) error {
	return a.notes.Delete(id)
}

func (a *App) ListNotes() ([]notes.Summary, error) {
	return a.notes.List()
}

func (a *App) ReconcileNote(id int64) (notes.Note, error) {
	return a.notes.ReconcileNote(id)
}

func (a *App) CheckNoteFileStatus(id int64) (notes.FileStatus, error) {
	return a.notes.CheckFileStatus(id)
}

func (a *App) ReconcileAllNotes() (notes.ReconcileResult, error) {
	return a.notes.ReconcileAll()
}

func (a *App) RestoreCachedCopy(id int64) (notes.Note, error) {
	return a.notes.RestoreCachedCopy(id)
}

func (a *App) RelinkNoteFromPath(id int64, sourcePath string) (notes.Note, error) {
	if err := a.requirePickedPath(sourcePath); err != nil {
		return notes.Note{}, err
	}
	return a.notes.RelinkFromPath(id, sourcePath)
}

func (a *App) RemoveNoteFromWorkspace(id int64) error {
	return a.notes.RemoveFromWorkspace(id)
}

func (a *App) ListOrphanMarkdown() ([]notes.OrphanMarkdown, error) {
	return a.notes.ListOrphanMarkdown()
}

func (a *App) ExportMarkdown(noteID int64, destPath string) error {
	if err := a.requirePickedPath(destPath); err != nil {
		return err
	}
	return a.export.ExportMarkdown(noteID, destPath)
}

func (a *App) ExportTxt(noteID int64, destPath string) error {
	if err := a.requirePickedPath(destPath); err != nil {
		return err
	}
	return a.export.ExportTxt(noteID, destPath)
}

func (a *App) ExportJSON(noteID int64, destPath string) error {
	if err := a.requirePickedPath(destPath); err != nil {
		return err
	}
	return a.export.ExportJSON(noteID, destPath)
}

func (a *App) ExportAnkiTSV(noteID int64, destPath string) error {
	if err := a.requirePickedPath(destPath); err != nil {
		return err
	}
	return a.export.ExportAnkiTSV(noteID, destPath)
}

func (a *App) ExportAnkiApkg(noteID int64, destPath string) error {
	if err := a.requirePickedPath(destPath); err != nil {
		return err
	}
	return a.export.ExportAnkiApkg(noteID, destPath)
}

func (a *App) StartExport(noteID int64, kind string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}
	path, err := platform.PickExportDestination(a.ctx, kind)
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	a.rememberPickedPath(path)
	return a.ops.Start("export", kind, func(ctx context.Context, emit func(int, int, string)) (string, error) {
		var exportErr error
		switch strings.ToLower(kind) {
		case "markdown", "md":
			exportErr = a.export.ExportMarkdown(noteID, path)
		case "txt", "text":
			exportErr = a.export.ExportTxt(noteID, path)
		case "json":
			exportErr = a.export.ExportJSON(noteID, path)
		case "anki", "anki-tsv", "tsv":
			exportErr = a.export.ExportAnkiTSV(noteID, path)
		case "anki-apkg", "apkg":
			exportErr = a.export.ExportAnkiApkg(noteID, path)
		case "pdf":
			exportErr = a.export.ExportPDF(noteID, path)
		default:
			return "", fmt.Errorf("unsupported export kind %q", kind)
		}
		return finishExport(path, exportErr, emit)
	})
}

func finishExport(path string, exportErr error, emit func(int, int, string)) (string, error) {
	if exportErr != nil {
		return "", exportErr
	}
	filename := filepath.Base(path)
	emit(1, 1, filename)
	return "exported " + filename, nil
}

func (a *App) PickExportDestination(kind string) (string, error) {
	return a.rememberPickedResult(platform.PickExportDestination(a.ctx, kind))
}

func (a *App) CreateTag(name string) (tags.Tag, error) {
	return a.tags.Create(name)
}

func (a *App) ListTags() ([]tags.Tag, error) {
	return a.tags.List()
}

func (a *App) AttachTag(noteID int64, tagID int64) error {
	return a.tags.Attach(noteID, tagID)
}

func (a *App) DetachTag(noteID int64, tagID int64) error {
	return a.tags.Detach(noteID, tagID)
}

func (a *App) ListTagsForNote(noteID int64) ([]tags.Tag, error) {
	return a.tags.ListForNote(noteID)
}

func (a *App) SyncBodyTags(noteID int64, body string) ([]tags.Tag, error) {
	return a.tags.SyncBodyTags(noteID, body)
}

func (a *App) ImportFile(path string) (notes.Note, error) {
	if err := a.requirePickedPath(path); err != nil {
		return notes.Note{}, err
	}
	return a.ingest.ImportFile(path)
}

func (a *App) ImportSourceDocument(path string) (sourcedocs.Document, error) {
	if a.sourcedocs == nil {
		return sourcedocs.Document{}, fmt.Errorf("source document service is not ready")
	}
	if err := a.requirePickedPath(path); err != nil {
		return sourcedocs.Document{}, err
	}
	return a.sourcedocs.Import(path)
}

func (a *App) IndexSourceDocument(id int64) error {
	if a.sourcedocs == nil {
		return fmt.Errorf("source document service is not ready")
	}
	if a.rag == nil {
		return fmt.Errorf("rag service is not ready")
	}
	doc, err := a.sourcedocs.Get(id)
	if err != nil {
		return err
	}
	text, err := a.sourcedocs.Text(context.Background(), id)
	if err != nil {
		return err
	}
	return a.rag.IndexKB(doc.ID, doc.Title, text, doc.ContentHash)
}

func (a *App) GetSourceDocumentText(id int64) (string, error) {
	if a.sourcedocs == nil {
		return "", fmt.Errorf("source document service is not ready")
	}
	return a.sourcedocs.Text(context.Background(), id)
}

func (a *App) ensureWorkspaceForImport() error {
	if _, err := a.workspaces.Current(); err == nil {
		return nil
	}
	if _, err := a.OpenDefaultWorkspace(); err == nil {
		return nil
	}
	_, err := a.CreateDefaultWorkspace("Study Notes")
	return err
}

func (a *App) StartImport(kind string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}
	if err := a.ensureWorkspaceForImport(); err != nil {
		return "", err
	}
	switch strings.ToLower(kind) {
	case "txt", "markdown", "md":
		path, err := platform.PickTXTImportFile(a.ctx)
		if err != nil {
			return "", err
		}
		if path == "" {
			return "", nil
		}
		a.rememberPickedPath(path)
		return a.ops.Start("import", kind, func(ctx context.Context, emit func(int, int, string)) (string, error) {
			note, err := a.ingest.ImportFile(path)
			if err != nil {
				return "", err
			}
			emit(1, 1, filepath.Base(path))
			_, _ = a.notes.ReconcileAll()
			return fmt.Sprintf("imported %s", note.Title), nil
		})
	case "pdf":
		path, err := platform.PickPDFImportFile(a.ctx)
		if err != nil {
			return "", err
		}
		if path == "" {
			return "", nil
		}
		a.rememberPickedPath(path)
		return a.ops.Start("import", "pdf", func(ctx context.Context, emit func(int, int, string)) (string, error) {
			note, err := a.ingest.ImportPDF(path)
			if err != nil {
				return "", err
			}
			emit(1, 1, filepath.Base(path))
			_, _ = a.notes.ReconcileAll()
			return fmt.Sprintf("imported %s", note.Title), nil
		})
	case "obsidian":
		path, err := platform.PickObsidianImportFolder(a.ctx)
		if err != nil {
			return "", err
		}
		if path == "" {
			return "", nil
		}
		a.rememberPickedPath(path)
		return a.ops.Start("import", "obsidian", func(ctx context.Context, emit func(int, int, string)) (string, error) {
			count, err := a.ingest.ImportDirectory(path, func(progress ingest.Progress) {
				if ctx.Err() != nil {
					return
				}
				emit(progress.Current, progress.Total, progress.CurrentFile)
			})
			if err != nil {
				return "", err
			}
			_, _ = a.notes.ReconcileAll()
			return fmt.Sprintf("imported %d notes", count), nil
		})
	default:
		return "", fmt.Errorf("unsupported import kind %q", kind)
	}
}

func (a *App) StartObsidianImport(path string) error {
	// Internal/test compatibility path. Prefer StartImport("obsidian").
	if err := a.requirePickedPath(path); err != nil {
		return err
	}
	if a.ctx == nil {
		return fmt.Errorf("app is not ready")
	}
	if err := a.ensureWorkspaceForImport(); err != nil {
		return err
	}
	if a.ops == nil {
		return fmt.Errorf("operation coordinator is not ready")
	}
	_, err := a.ops.Start("import", "obsidian", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		count, importErr := a.ingest.ImportDirectoryContext(ctx, path, func(progress ingest.Progress) {
			runtime.EventsEmit(a.ctx, "import:progress", progress)
			emit(progress.Current, progress.Total, filepath.Base(progress.CurrentFile))
		})
		if importErr != nil {
			runtime.EventsEmit(a.ctx, "import:error", map[string]any{"kind": "obsidian", "message": importErr.Error()})
			return "", importErr
		}
		runtime.EventsEmit(a.ctx, "import:done", map[string]any{"kind": "obsidian", "imported": count})
		_, _ = a.notes.ReconcileAll()
		return fmt.Sprintf("imported %d notes", count), nil
	})
	return err
}

func (a *App) StartSourceDocumentImport() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("app is not ready")
	}
	if err := a.ensureWorkspaceForImport(); err != nil {
		return "", err
	}
	path, err := platform.PickPDFImportFile(a.ctx)
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	a.rememberPickedPath(path)
	return a.ops.Start("import", "kb-pdf", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		doc, err := a.ImportSourceDocument(path)
		if err != nil {
			return "", err
		}
		emit(1, 1, filepath.Base(path))
		return fmt.Sprintf("imported %s", doc.Title), nil
	})
}

func (a *App) PickObsidianImportFolder() (string, error) {
	return a.rememberPickedResult(platform.PickObsidianImportFolder(a.ctx))
}

func (a *App) PickWorkspaceFilesFolder() (string, error) {
	return a.rememberPickedResult(platform.PickWorkspaceFilesFolder(a.ctx))
}

func (a *App) PickPDFImportFile() (string, error) {
	return a.rememberPickedResult(platform.PickPDFImportFile(a.ctx))
}

func (a *App) PickTXTImportFile() (string, error) {
	return a.rememberPickedResult(platform.PickTXTImportFile(a.ctx))
}

func (a *App) ListFlashcards(noteID int64) ([]flashcards.Flashcard, error) {
	return a.flashcards.ListByNote(noteID)
}

func (a *App) CreateFlashcard(noteID int64, front string, back string) (flashcards.Flashcard, error) {
	return a.flashcards.Create(noteID, front, back)
}

func (a *App) UpdateFlashcard(id int64, front string, back string) (flashcards.Flashcard, error) {
	return a.flashcards.Update(id, front, back)
}

func (a *App) DeleteFlashcard(id int64) error {
	return a.flashcards.Delete(id)
}

func (a *App) ReorderFlashcards(noteID int64, orderedIDs []int64) error {
	return a.flashcards.Reorder(noteID, orderedIDs)
}

func (a *App) ListDueCards(limit int) ([]review.DueCard, error) {
	return a.review.ListDue(limit)
}

func (a *App) RateCard(reviewItemID int64, rating string) (review.DueCard, error) {
	return a.review.Rate(reviewItemID, rating)
}

func (a *App) PreviewCardRatings(reviewItemID int64) ([]review.RatingPreview, error) {
	return a.review.PreviewRatings(reviewItemID)
}

func (a *App) ListReviewHistory(noteID int64) ([]review.HistoryEntry, error) {
	return a.review.ListHistory(noteID)
}

func (a *App) StartQuiz(noteID int64) (quizzes.StartResult, error) {
	return a.quizzes.Start(noteID)
}

func (a *App) SubmitQuizAnswer(attemptID int64, questionID int64, userAnswer string) (quizzes.Question, error) {
	return a.quizzes.SubmitAnswer(attemptID, questionID, userAnswer)
}

func (a *App) CompleteQuiz(attemptID int64) (quizzes.Attempt, error) {
	return a.quizzes.Complete(attemptID)
}

func (a *App) ListQuizAttempts(noteID int64) ([]quizzes.Attempt, error) {
	return a.quizzes.ListAttempts(noteID)
}

func (a *App) OllamaReady() bool {
	return a.runtime != nil && a.runtime.Ready()
}

func (a *App) RecommendedChatModel() string {
	return ai.RecommendForHost().ChatModel
}

func (a *App) ListChatModelChoices() []ai.ChatModelChoice {
	return ai.MarkInstalledChoices(ai.ListChatModelChoices(), a.installedModels())
}

func (a *App) installedModels() []string {
	if a.runtime == nil {
		return nil
	}
	ids, err := a.runtime.NewPuller().ListInstalled(context.Background())
	if err != nil {
		return nil
	}
	return ids
}

func (a *App) SelectedChatModel() (string, error) {
	recommended := ai.RecommendForHost().ChatModel
	if a.workspaces == nil {
		return recommended, nil
	}
	current, err := a.workspaces.Current()
	if err != nil {
		return recommended, nil
	}
	stored, err := ai.LoadSelectedChatModel(current.DB())
	if err != nil {
		return "", err
	}
	return ai.ResolveChatModel(stored, ai.ProbeHardware()), nil
}

func (a *App) SetSelectedChatModel(id string) error {
	if a.workspaces == nil {
		return fmt.Errorf("workspace is not open")
	}
	current, err := a.workspaces.Current()
	if err != nil {
		return err
	}
	return ai.SaveSelectedChatModel(current.DB(), id)
}

func (a *App) ListDownloadableModels() []ai.DownloadableModel {
	return ai.ListDownloadableModelsFor(ai.ProbeHardware(), a.installedModels())
}

func (a *App) StartModelPull(id string) (string, error) {
	if err := ai.ValidateModelID(id); err != nil {
		return "", err
	}
	if a.runtime == nil {
		return "", fmt.Errorf("local AI is not configured")
	}
	if !a.runtime.Ready() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := a.runtime.Start(ctx); err != nil {
			a.logger.Warn("ollama runtime start failed")
			return "", fmt.Errorf("local AI is not ready: could not start Ollama")
		}
	}
	if a.ops == nil {
		return "", fmt.Errorf("operations are not ready")
	}
	modelID := strings.TrimSpace(id)
	return a.ops.Start("model-pull", modelID, func(ctx context.Context, emit func(int, int, string)) (string, error) {
		err := a.runtime.NewPuller().PullOne(ctx, modelID, func(pp ai.PullProgress) {
			a.emitEvent("model:pull", map[string]any{
				"model":     pp.Model,
				"status":    pp.Status,
				"completed": pp.Completed,
				"total":     pp.Total,
			})
			if pp.Total > 0 {
				emit(int(pp.Completed), int(pp.Total), pp.Model)
			}
		})
		if err != nil {
			status := "error"
			if ctx.Err() != nil {
				status = "canceled"
			}
			a.emitEvent("model:pull", map[string]any{"model": modelID, "status": status})
			return "", err
		}
		a.emitEvent("model:pull", map[string]any{"model": modelID, "status": "done"})
		return "pulled " + modelID, nil
	})
}

// CancelModelPull stops an in-flight download started by StartModelPull.
func (a *App) CancelModelPull(jobID string) error {
	if a.ops == nil {
		return fmt.Errorf("operations are not ready")
	}
	a.ops.Cancel(strings.TrimSpace(jobID))
	return nil
}

// RemoveModel deletes a downloaded model so the user can reclaim disk space.
func (a *App) RemoveModel(id string) error {
	if a.runtime == nil {
		return fmt.Errorf("local AI is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return a.runtime.NewPuller().RemoveModel(ctx, strings.TrimSpace(id))
}

func (a *App) GetChatPreprompt() (string, error) {
	if a.chat == nil {
		return "", fmt.Errorf("chat service is not ready")
	}
	return a.chat.GetPreprompt()
}

func (a *App) SetChatPreprompt(text string) error {
	if a.chat == nil {
		return fmt.Errorf("chat service is not ready")
	}
	return a.chat.SetPreprompt(text)
}

func (a *App) StartChat(noteID int64, modelID, mode, message, selection string) (string, error) {
	if a.chat == nil {
		return "", fmt.Errorf("chat service is not ready")
	}
	return a.chat.StartSend(context.Background(), noteID, modelID, mode, message, selection)
}

func (a *App) ListChatMessages(noteID int64) ([]chat.Message, error) {
	if a.chat == nil {
		return nil, fmt.Errorf("chat service is not ready")
	}
	return a.chat.ListMessages(noteID)
}

func (a *App) StartGeneralChat(modelID, mode, message string) (string, error) {
	if a.generalchat == nil {
		return "", fmt.Errorf("general chat service is not ready")
	}
	return a.generalchat.StartSend(context.Background(), modelID, mode, message)
}

func (a *App) ListGeneralChatMessages() ([]generalchat.Message, error) {
	if a.generalchat == nil {
		return nil, fmt.Errorf("general chat service is not ready")
	}
	return a.generalchat.ListMessages()
}

func (a *App) ProposeChatAction(noteID int64, kind, selection string) (chat.Proposal, error) {
	if a.chat == nil {
		return chat.Proposal{}, fmt.Errorf("chat service is not ready")
	}
	return a.chat.ProposeAction(context.Background(), noteID, kind, selection)
}

func (a *App) ConfirmChatFlashcards(noteID, proposalID int64) error {
	if a.chat == nil {
		return fmt.Errorf("chat service is not ready")
	}
	return a.chat.ConfirmFlashcards(context.Background(), noteID, proposalID)
}

func (a *App) GetNoteSummary(noteID int64) (summaries.Summary, error) {
	if a.summaries == nil {
		return summaries.Summary{}, fmt.Errorf("summary service is not ready")
	}
	return a.summaries.Get(noteID)
}

func (a *App) GenerateNoteSummary(noteID int64, modelID string) (summaries.Summary, error) {
	if a.summaries == nil {
		return summaries.Summary{}, fmt.Errorf("summary service is not ready")
	}
	a.emitAIProgress("generate_summary", "started")
	summary, err := a.summaries.Generate(context.Background(), noteID, modelID)
	if err != nil {
		a.emitAIProgress("generate_summary", "error")
		return summaries.Summary{}, err
	}
	a.emitAIProgress("generate_summary", "done")
	return summary, nil
}

func (a *App) UpdateNoteSummary(noteID int64, markdown string) (summaries.Summary, error) {
	if a.summaries == nil {
		return summaries.Summary{}, fmt.Errorf("summary service is not ready")
	}
	return a.summaries.Update(noteID, markdown)
}

func (a *App) SummarizeSelection(noteID int64, modelID, selection string) (studyactions.Artifact, error) {
	if a.studyactions == nil {
		return studyactions.Artifact{}, fmt.Errorf("study actions service is not ready")
	}
	a.emitAIProgress("summarize_selection", "started")
	artifact, err := a.studyactions.SummarizeSelection(context.Background(), noteID, modelID, selection)
	if err != nil {
		a.emitAIProgress("summarize_selection", "error")
		return studyactions.Artifact{}, err
	}
	a.emitAIProgress("summarize_selection", "done")
	return artifact, nil
}

func (a *App) ExplainSelection(noteID int64, modelID, selection string) (studyactions.Artifact, error) {
	if a.studyactions == nil {
		return studyactions.Artifact{}, fmt.Errorf("study actions service is not ready")
	}
	a.emitAIProgress("explain_selection", "started")
	artifact, err := a.studyactions.ExplainSelection(context.Background(), noteID, modelID, selection)
	if err != nil {
		a.emitAIProgress("explain_selection", "error")
		return studyactions.Artifact{}, err
	}
	a.emitAIProgress("explain_selection", "done")
	return artifact, nil
}

func (a *App) DraftFlashcards(noteID int64, modelID, selectionOrBody string) (studyactions.Artifact, error) {
	if a.studyactions == nil {
		return studyactions.Artifact{}, fmt.Errorf("study actions service is not ready")
	}
	a.emitAIProgress("draft_flashcards", "started")
	artifact, err := a.studyactions.DraftFlashcards(context.Background(), noteID, modelID, selectionOrBody)
	if err != nil {
		a.emitAIProgress("draft_flashcards", "error")
		return studyactions.Artifact{}, err
	}
	a.emitAIProgress("draft_flashcards", "done")
	return artifact, nil
}

func (a *App) emitAIProgress(phase, status string) {
	a.emitEvent("ai:progress", map[string]string{"phase": phase, "status": status})
}
