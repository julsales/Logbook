package main

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"logbook/internal/ai"
	appinfra "logbook/internal/app"
	"logbook/internal/chat"
	"logbook/internal/export"
	"logbook/internal/flashcards"
	"logbook/internal/generalchat"
	"logbook/internal/ingest"
	"logbook/internal/ml/enemstudy"
	"logbook/internal/ml/studystats"
	"logbook/internal/notebooks"
	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/preferences"
	"logbook/internal/quizgen"
	"logbook/internal/quizzes"
	"logbook/internal/rag"
	"logbook/internal/review"
	"logbook/internal/sourcedocs"
	"logbook/internal/studyactions"
	"logbook/internal/studytools"
	"logbook/internal/summaries"
	"logbook/internal/tags"
	"logbook/internal/trash"
	"logbook/internal/workspace"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	runtimeStartupTimeout = 30 * time.Second
	// ragFlushTimeout bounds how long a general-chat question waits for pending
	// note indexing before it retrieves from what is already indexed.
	ragFlushTimeout = 15 * time.Second
)

type App struct {
	language      *ai.LanguageService
	contextWindow *ai.ContextService
	ctx           context.Context
	chat          *chat.Service
	enemStudy     *enemstudy.Service
	export        *export.Service
	folderImports *appinfra.FolderImports
	flashcards    *flashcards.Service
	generalchat   *generalchat.Service
	ingest        *ingest.Service
	logger        *slog.Logger
	models        *ai.ModelManager
	notebooks     *notebooks.Service
	notes         *notes.Service
	ops           *appinfra.Operations
	picked        *appinfra.PickedPaths
	preferences   *preferences.Store
	quizzes       *quizzes.Service
	quizgen       *quizgen.Service
	rag           *rag.Service
	ragSync       *rag.AutoSync
	review        *review.Service
	runtime       *ai.Runtime
	usedModels    *ai.UsedModels
	sourceImports *appinfra.SourceImports
	sourcedocs    *sourcedocs.Service
	aiStudy       *appinfra.AIStudy
	studyactions  *studyactions.Service
	studystats    *studystats.Service
	summaries     *summaries.Service
	tags          *tags.Service
	trash         *trash.Service
	watcher       *notes.Watcher
	workspaces    *workspace.Service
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
	language := ai.NewLanguageService(workspaces)
	// ProbeHardware coalesces and caches nvidia-smi probes once settled, while
	// still retrying after a transient GPU wake-up failure.
	contextWindow := ai.NewContextService(workspaces, ai.ProbeHardware)
	usedModels := &ai.UsedModels{}
	completer := &ai.ChatClient{Logger: logger, OutputLanguage: language.Resolved, ContextTokens: contextWindow.TokensFor, Used: usedModels}
	aiCompleter := chat.ChatClientAdapter{Client: completer}
	chatService := chat.NewService(workspaces, noteService, aiCompleter, logger)
	quizService := quizzes.NewService(workspaces)
	ragService := rag.NewService(workspaces, logger)
	ragService.SetEmbedder(completer)
	ragService.SetNotes(noteService)
	ragSync := rag.NewAutoSync(ragService, nil, logger)
	noteService.SetOnChange(ragSync.Notify)
	generalChatService := generalchat.NewService(workspaces, rag.FreshRetriever{Service: ragService, Sync: ragSync, MaxWait: ragFlushTimeout}, aiCompleter, logger)
	sourcedocsService := sourcedocs.NewService(workspaces, logger)
	sourcedocsService.SetKBIndexer(ragService)
	studyactionsService := studyactions.NewService(workspaces, noteService, aiCompleter, logger)
	studytoolsService := studytools.NewService(workspaces, flashcardService, quizService)
	registerSocraticModel(logger)
	enemStudy := newENEMStudy(workspaces, noteService, completer, aiCompleter, flashcardService, quizService, logger)
	appDataRoot, err := platform.AppDataPath()
	if err != nil {
		appDataRoot = ""
	}
	notebookService := notebooks.NewService(workspaces, noteService)
	reviewService.LeaveOut(notebookService)
	app := &App{
		language:      language,
		contextWindow: contextWindow,
		usedModels:    usedModels,
		chat:          chatService,
		enemStudy:     enemStudy,
		export:        export.NewService(noteService, workspaces, flashcardService),
		flashcards:    flashcardService,
		generalchat:   generalChatService,
		ingest:        ingest.NewService(noteService, workspaces),
		notebooks:     notebookService,
		logger:        logger,
		notes:         noteService,
		picked:        appinfra.NewPickedPaths(),
		preferences:   newPreferencesStore(),
		quizzes:       quizService,
		quizgen:       quizgen.NewService(workspaces, noteService, quizService, completer, logger),
		rag:           ragService,
		ragSync:       ragSync,
		review:        reviewService,
		runtime:       ai.NewDefaultRuntime(appDataRoot, logger),
		sourcedocs:    sourcedocsService,
		studyactions:  studyactionsService,
		studystats:    studystats.NewService(workspaces),
		summaries:     summaries.NewService(workspaces, noteService, aiCompleter, logger),
		tags:          tags.NewService(workspaces),
		trash:         trash.NewService(noteService, notebookService),
		workspaces:    workspaces,
	}
	connectENEMJudges(enemStudy, completer, app.runtime, contextWindow.Hardware, logger)
	chatService.SetStudyTools(studyactionsService, flashcardService, quizService)
	chatService.SetTypedStudyTools(completer, studytoolsService)
	chatService.SetEmit(func(event string, payload any) {
		app.emitEvent(event, payload)
	})
	generalChatService.SetEmit(func(event string, payload any) {
		app.emitEvent(event, payload)
	})
	chatService.SetContextWindow(contextWindow.TokensFor)
	generalChatService.SetContextWindow(contextWindow.TokensFor)
	ragSync.SetEmit(app.emitEvent)
	// Any start that reuses an outdated system Ollama (startup or a later
	// model download) tells the UI, once per version.
	app.runtime.SetOutdatedHook(func(status ai.OllamaVersionStatus) {
		app.emitEvent("ollama:version", status)
	})
	app.ops = appinfra.NewOperations(func(event string, payload appinfra.OperationEvent) {
		app.emitEvent(event, payload)
	})
	chatService.SetJobStarter(app.ops)
	enemStudy.SetJobStarter(app.ops)
	enemStudy.SetEmit(app.emitEvent)
	app.quizgen.SetJobStarter(app.ops)
	app.quizgen.SetEmit(app.emitEvent)
	quizService.SetJudge(quizgen.Judge{Client: completer, Model: app.SelectedChatModel})
	app.quizgen.SetENEM(enemStudy)
	generalChatService.SetJobStarter(app.ops)
	app.aiStudy = appinfra.NewAIStudy(app.ops, app.summaries, studyactionsService, app.emitEvent)
	app.folderImports = appinfra.NewFolderImports(app.ops, app.ingest)
	app.sourceImports = appinfra.NewSourceImports(app.ops, sourcedocsService, app.ensureWorkspaceForImport, platform.PickPDFImportFile)
	app.models = ai.NewModelManager(logger, func(event string, payload map[string]any) {
		app.emitEvent(event, payload)
	})
	// A finished download of the embedding model is the moment notes that
	// were waiting for it can be embedded.
	app.models.SetOnInstalled(ragSync.OnModelInstalled)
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
		startCtx, cancel := context.WithTimeout(context.Background(), runtimeStartupTimeout)
		defer cancel()
		if err := a.runtime.Start(startCtx); err != nil {
			a.logger.Warn("ollama runtime start deferred")
			return
		}
		// The workspace may have opened, and failed its catch-up pass, before
		// the local engine was ready.
		if a.ragSync != nil {
			a.ragSync.Resync()
		}
	}()
}

func (a *App) shutdown(ctx context.Context) {
	if a.ops != nil {
		a.ops.CancelAllAndWait()
		a.ops.SetWorkspace("")
	}
	if a.models != nil {
		a.models.CancelAllAndWait()
	}
	if a.ragSync != nil {
		a.ragSync.Stop()
	}
	if a.watcher != nil {
		a.watcher.Stop()
	}
	if a.runtime != nil {
		// A system Ollama keeps running; free only what this session loaded.
		_ = a.runtime.UnloadUsed(context.WithoutCancel(ctx), a.usedModels)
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
	if a.ragSync != nil {
		a.ragSync.Start()
	}
	a.purgeTrashInBackground()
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
	if err := a.requirePickedWorkspacePath(path); err != nil {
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
	if err := a.requirePickedWorkspacePath(path); err != nil {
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
	if a.ragSync != nil {
		a.ragSync.Stop()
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
	if a.sourceImports == nil {
		return sourcedocs.Document{}, fmt.Errorf("source document service is not ready")
	}
	return a.sourceImports.Import(path)
}

func (a *App) IndexSourceDocument(id int64) error {
	if a.sourcedocs == nil {
		return fmt.Errorf("source document service is not ready")
	}
	return a.sourcedocs.IndexForRAG(context.Background(), id)
}

func (a *App) GetSourceDocumentText(id int64) (string, error) {
	if a.sourceImports == nil {
		return "", fmt.Errorf("source document service is not ready")
	}
	return a.sourceImports.Text(id)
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
	if a.sourceImports == nil {
		return "", fmt.Errorf("source document service is not ready")
	}
	return a.sourceImports.Start(a.ctx)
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

func (a *App) ListDueCardsForNotes(noteIDs []int64, limit int) ([]review.DueCard, error) {
	return a.review.ListDueForNotes(noteIDs, limit)
}

// CountDueCardsByNote counts the due cards of each note, however many there are.
func (a *App) CountDueCardsByNote() (map[int64]int, error) {
	return a.review.CountDueByNote()
}

// SetNoteInReview puts one note in or out of the flashcard review.
func (a *App) SetNoteInReview(noteID int64, inReview bool) error {
	return a.review.SetNoteInReview(noteID, inReview)
}

// ListNotesOutOfReview lists the notes left out of the review one by one.
func (a *App) ListNotesOutOfReview() ([]int64, error) {
	return a.review.NotesLeftOut()
}

// NoteReviewChoice says whether the note and its notebook are in the review.
func (a *App) NoteReviewChoice(noteID int64) (review.NoteChoice, error) {
	return a.review.NoteChoice(noteID)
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

func (a *App) OllamaReady() bool {
	return a.runtime != nil && a.runtime.Ready()
}

// OllamaVersionStatus reports whether a reused system Ollama is older than
// the app supports.
func (a *App) OllamaVersionStatus() ai.OllamaVersionStatus {
	return a.runtime.VersionStatus()
}

func (a *App) RecommendedChatModel() string {
	return ai.RecommendForLanguage(ai.ProbeHardware(), a.outputLanguage()).ChatModel
}

func (a *App) ListChatModelChoices() []ai.ChatModelChoice {
	return ai.MarkInstalledChoices(ai.ListChatModelChoicesForLanguage(ai.ProbeHardware(), a.outputLanguage()), a.installedModels())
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
	recommended := ai.RecommendForLanguage(ai.ProbeHardware(), a.outputLanguage()).ChatModel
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
	return ai.ResolveChatModelForLanguage(stored, ai.ProbeHardware(), a.outputLanguage()), nil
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
	return ai.ListDownloadableModelsForLanguage(ai.ProbeHardware(), a.installedModels(), a.outputLanguage())
}

func (a *App) StartModelPull(id string) (string, error) {
	if a.models == nil {
		return "", fmt.Errorf("local AI is not configured")
	}
	return a.models.StartPull(a.runtime, id)
}

// CancelModelPull stops an in-flight download started by StartModelPull.
func (a *App) CancelModelPull(jobID string) error {
	if a.models == nil {
		return fmt.Errorf("local AI is not configured")
	}
	return a.models.CancelPull(jobID)
}

// RemoveModel deletes a downloaded model so the user can reclaim disk space.
func (a *App) RemoveModel(id string) error {
	if a.models == nil {
		return fmt.Errorf("local AI is not configured")
	}
	return a.models.Remove(a.runtime, id)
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
	modelID, err := a.chatModelFor(mode, modelID)
	if err != nil {
		return "", err
	}
	return a.chat.StartSend(context.Background(), noteID, modelID, mode, message, selection)
}

func (a *App) SteerChat(noteID int64, jobID, modelID, mode, message, selection string) (string, error) {
	if a.chat == nil {
		return "", fmt.Errorf("chat service is not ready")
	}
	modelID, err := a.chatModelFor(mode, modelID)
	if err != nil {
		return "", err
	}
	return a.chat.StartSteer(context.Background(), noteID, jobID, modelID, mode, message, selection)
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
	modelID, err := a.chatModelFor(mode, modelID)
	if err != nil {
		return "", err
	}
	return a.generalchat.StartSend(context.Background(), modelID, mode, message)
}

func (a *App) SteerGeneralChat(jobID, modelID, mode, message string) (string, error) {
	if a.generalchat == nil {
		return "", fmt.Errorf("general chat service is not ready")
	}
	modelID, err := a.chatModelFor(mode, modelID)
	if err != nil {
		return "", err
	}
	return a.generalchat.StartSteer(context.Background(), jobID, modelID, mode, message)
}

// NewGeneralChat starts a new, empty general-chat conversation.
func (a *App) NewGeneralChat() error {
	if a.generalchat == nil {
		return fmt.Errorf("general chat service is not ready")
	}
	return a.generalchat.NewConversation()
}

// ListGeneralChats lists the general-chat conversations, latest activity first.
func (a *App) ListGeneralChats() ([]generalchat.Conversation, error) {
	if a.generalchat == nil {
		return nil, fmt.Errorf("general chat service is not ready")
	}
	return a.generalchat.ListConversations()
}

// OpenGeneralChat reopens an earlier general-chat conversation.
func (a *App) OpenGeneralChat(id int64) error {
	if a.generalchat == nil {
		return fmt.Errorf("general chat service is not ready")
	}
	return a.generalchat.OpenConversation(id)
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

// StartChatAction starts a typed flashcard or quiz proposal asynchronously.
// Results arrive through chat:action:done / chat:action:error.
func (a *App) StartChatAction(noteID int64, modelID, kind, selection string) (string, error) {
	if a.chat == nil {
		return "", fmt.Errorf("chat service is not ready")
	}
	return a.chat.StartTypedAction(context.Background(), noteID, modelID, kind, selection)
}

func (a *App) DismissChatStudyProposal(noteID, proposalID int64) error {
	if a.chat == nil {
		return fmt.Errorf("chat service is not ready")
	}
	return a.chat.DismissTypedProposal(context.Background(), noteID, proposalID)
}

func (a *App) ConfirmChatStudyFlashcards(noteID, proposalID int64) error {
	if a.chat == nil {
		return fmt.Errorf("chat service is not ready")
	}
	return a.chat.ConfirmTypedFlashcards(context.Background(), noteID, proposalID)
}

func (a *App) StartChatQuiz(noteID, proposalID int64) (quizzes.StartResult, error) {
	if a.chat == nil {
		return quizzes.StartResult{}, fmt.Errorf("chat service is not ready")
	}
	return a.chat.StartTypedQuiz(context.Background(), noteID, proposalID)
}

func (a *App) ConfirmChatFlashcards(noteID, proposalID int64) error {
	if a.chat == nil {
		return fmt.Errorf("chat service is not ready")
	}
	return a.chat.ConfirmFlashcards(context.Background(), noteID, proposalID)
}

func (a *App) GetNoteSummary(noteID int64) (summaries.Summary, error) {
	return a.aiStudy.GetNoteSummary(noteID)
}

func (a *App) GenerateNoteSummary(noteID int64, modelID string) (summaries.Summary, error) {
	return a.aiStudy.GenerateNoteSummary(noteID, modelID)
}

func (a *App) UpdateNoteSummary(noteID int64, markdown string) (summaries.Summary, error) {
	return a.aiStudy.UpdateNoteSummary(noteID, markdown)
}

func (a *App) DraftNoteSummary(noteID int64, modelID string) (summaries.Summary, error) {
	return a.aiStudy.DraftNoteSummary(noteID, modelID)
}

func (a *App) SaveNoteSummary(noteID int64, markdown string, sourceHash string) (summaries.Summary, error) {
	return a.aiStudy.SaveNoteSummary(noteID, markdown, sourceHash)
}

func (a *App) DeleteNoteSummary(noteID int64) error {
	return a.aiStudy.DeleteNoteSummary(noteID)
}

func (a *App) SummarizeSelection(noteID int64, modelID, selection string) (studyactions.Artifact, error) {
	return a.aiStudy.SummarizeSelection(noteID, modelID, selection)
}

func (a *App) ExplainSelection(noteID int64, modelID, selection string) (studyactions.Artifact, error) {
	return a.aiStudy.ExplainSelection(noteID, modelID, selection)
}

func (a *App) DraftFlashcards(noteID int64, modelID, selectionOrBody string) (studyactions.Artifact, error) {
	return a.aiStudy.DraftFlashcards(noteID, modelID, selectionOrBody)
}

// rememberPickedPath approves a path chosen with a native file picker and
// records it for source-document imports.
func (a *App) rememberPickedPath(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	a.sourceImports.Remember(path)
	a.picked.Remember(path)
}

func (a *App) requirePickedPath(path string) error {
	return a.picked.Require(path)
}

func (a *App) requirePickedWorkspacePath(path string) error {
	return a.picked.RequireWorkspace(path)
}

func (a *App) rememberPickedResult(path string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	a.rememberPickedPath(path)
	return path, nil
}

func (a *App) languageService() *ai.LanguageService {
	if a.language != nil {
		return a.language
	}
	if a.workspaces == nil {
		return ai.NewLanguageService(nil)
	}
	return ai.NewLanguageService(a.workspaces)
}
func (a *App) GetAILanguage() (ai.LanguageSettings, error) { return a.languageService().Settings() }

// GetAIContext reports the chat context window: the stored choice (0 = Auto)
// and the window the selected chat model gets.
func (a *App) GetAIContext() (ai.ContextSettings, error) {
	if a.contextWindow == nil {
		return ai.ContextSettings{}, fmt.Errorf("AI context setting is not ready")
	}
	model, err := a.SelectedChatModel()
	if err != nil {
		return ai.ContextSettings{}, err
	}
	return a.contextWindow.Settings(model), nil
}

// SetAIContext stores the chat context window in tokens; 0 means Auto.
func (a *App) SetAIContext(tokens int) error {
	if a.contextWindow == nil {
		return fmt.Errorf("AI context setting is not ready")
	}
	return a.contextWindow.Save(tokens)
}
func (a *App) SetAILanguage(code string) error { return a.languageService().Save(code) }
func (a *App) outputLanguage() string {
	code, err := a.languageService().Resolved()
	if err != nil {
		return "en"
	}
	return code
}
