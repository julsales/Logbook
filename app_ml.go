package main

// ML track (logbook-ml: docs/specs/ml-track.md): the Wails methods of the optional
// ENEM pack. Every ML feature the app exposes goes through this file. The ML
// code itself (derived questions, ENEM dataset, classifier, Socratic model) is
// the Go module github.com/Logbook-Team/Logbook-ML; the app keeps only the
// study services built on it (internal/enemstudy, internal/studystats).

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/Logbook-Team/Logbook-ML/src/ml/derived"
	"github.com/Logbook-Team/Logbook-ML/src/ml/enem"
	"github.com/Logbook-Team/Logbook-ML/src/ml/enemmodel"
	"github.com/Logbook-Team/Logbook-ML/src/ml/socratic"

	"logbook/internal/ai"
	"logbook/internal/chat"
	"logbook/internal/enemstudy"
	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/quizzes"
	"logbook/internal/studystats"
	"logbook/internal/workspace"
)

// enemDeriveTimeout bounds one base question on the 30 s minimum-hardware target.
const enemDeriveTimeout = 2 * time.Minute

// newENEMStudy wires the ENEM features to the downloadable ENEM model, kept in
// the app data folder so every workspace shares one download.
func newENEMStudy(workspaces *workspace.Service, noteService *notes.Service, completer *ai.ChatClient, aiCompleter chat.ChatClientAdapter, cards *flashcards.Service, quizService *quizzes.Service, logger *slog.Logger) *enemstudy.Service {
	dataset := enem.NewService(workspaceDB(workspaces), completer, logger)
	model := &enemmodel.Store{}
	if path, err := platform.AppDataPath("ml", enemmodel.FileName); err == nil {
		model.Path = path
	} else {
		logger.Error("ENEM model folder unavailable", "error", err)
	}
	filter := enemstudy.ModelFilter{Model: model, Embedder: completer, Logger: logger}
	service := enemstudy.NewService(workspaces, noteService, dataset, derived.Generator{Completer: aiCompleter, Timeout: enemDeriveTimeout}, filter, cards, quizService, logger)
	service.SetModel(model, enemmodel.Published)
	return service
}

// workspaceDB gives the ML module the database of the open workspace (nil when
// none is open); the ENEM tables come from migration 007.
func workspaceDB(workspaces *workspace.Service) enem.Database {
	return func() (*sql.DB, error) {
		current, err := workspaces.Current()
		if err != nil || current == nil {
			return nil, err
		}
		return current.DB(), nil
	}
}

// StudyIndicators reports retention, retrievability and ENEM quiz accuracy per
// area plus the FSRS log loss over the student's real reviews (RF12).
func (a *App) StudyIndicators() (studystats.Report, error) {
	return a.studystats.Report()
}

// ENEMModelStatus reports whether the ENEM predictive model is published and
// downloaded. Every ENEM surface stays hidden until it is installed.
func (a *App) ENEMModelStatus() (enemstudy.Status, error) {
	return a.enemStudy.ModelStatus()
}

// StartENEMModelDownload downloads the ENEM predictive model (classifier plus
// the questions it needs) in a background job. Progress arrives through
// operation:progress / operation:done and enem:model:installed.
func (a *App) StartENEMModelDownload() (string, error) {
	return a.enemStudy.StartModelDownload()
}

// RemoveENEMModel uninstalls the ENEM predictive model.
func (a *App) RemoveENEMModel() error {
	return a.enemStudy.RemoveModel()
}

// StartENEMGeneration derives ENEM questions for the note in a background job;
// results arrive through enem:generation:done / enem:generation:error.
func (a *App) StartENEMGeneration(noteID int64, modelID string) (string, error) {
	return a.enemStudy.StartGeneration(noteID, modelID)
}

func (a *App) ListENEMDerivedQuestions(noteID int64) ([]enemstudy.DerivedQuestion, error) {
	return a.enemStudy.ListUsable(noteID)
}

func (a *App) StartENEMQuiz(noteID int64) (quizzes.StartResult, error) {
	return a.enemStudy.StartQuiz(noteID)
}

func (a *App) ConfirmENEMFlashcards(noteID int64, derivedIDs []int64) ([]flashcards.Flashcard, error) {
	return a.enemStudy.ConfirmFlashcards(noteID, derivedIDs)
}

// registerSocraticModel lets the Socratic model through the model allowlist so
// it can be pulled and used for Socratic mode.
func registerSocraticModel(logger *slog.Logger) {
	if err := ai.AllowModel(socratic.ModelID); err != nil {
		logger.Error("Socratic model id rejected", "error", err)
	}
}

// SocraticModelStatus reports whether the Socratic model is published and
// downloaded. Socratic mode is available only once it is installed.
func (a *App) SocraticModelStatus() socratic.Status {
	return socratic.StatusOf(a.installedModels())
}

// StartSocraticModelDownload pulls the Socratic model through Ollama. Progress
// arrives through model:pull events for socratic.ModelID.
func (a *App) StartSocraticModelDownload() (string, error) {
	if !socratic.Published {
		return "", fmt.Errorf("the Socratic model has not been published yet")
	}
	return a.StartModelPull(socratic.ModelID)
}

// RemoveSocraticModel deletes the Socratic model; Socratic mode turns off.
func (a *App) RemoveSocraticModel() error {
	return a.RemoveModel(socratic.ModelID)
}

// chatModelFor routes Socratic mode to the Socratic model and leaves every
// other mode on the model the student selected.
func (a *App) chatModelFor(mode, selected string) (string, error) {
	if mode != socratic.Mode {
		return selected, nil
	}
	return socratic.ChatModel(mode, selected, a.installedModels())
}
