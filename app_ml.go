package main

// ML track (Logbook-ML docs/specs/ml-track.md): the Wails methods of the optional
// ENEM pack. Every ML feature the app exposes goes through this file; the
// production code lives under internal/ml/.

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"logbook/internal/ai"
	"logbook/internal/chat"
	"logbook/internal/flashcards"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/enemmodel"
	"logbook/internal/ml/enemstudy"
	"logbook/internal/ml/judge"
	"logbook/internal/ml/socratic"
	"logbook/internal/ml/studystats"
	"logbook/internal/notes"
	"logbook/internal/platform"
	"logbook/internal/quizzes"
	"logbook/internal/workspace"
)

// enemDeriveTimeout bounds one base question on the 30 s minimum-hardware target.
const enemDeriveTimeout = 2 * time.Minute

// enemJudgeTimeout bounds one judged question, model load included. A judge
// that reasons takes about 20 s on a 16 GB card and far longer without one.
const enemJudgeTimeout = 10 * time.Minute

// newENEMStudy wires the ENEM features to the downloadable ENEM model, kept in
// the app data folder so every workspace shares one download.
func newENEMStudy(workspaces *workspace.Service, noteService *notes.Service, completer *ai.ChatClient, aiCompleter chat.ChatClientAdapter, cards *flashcards.Service, quizService *quizzes.Service, logger *slog.Logger) *enemstudy.Service {
	dataset := enem.NewService(workspaces, completer, logger)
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

// connectENEMJudges gives the ENEM features the local judge models: Ollama
// answers through completer, and runtime says which models are downloaded.
func connectENEMJudges(service *enemstudy.Service, completer *ai.ChatClient, runtime *ai.Runtime, hardware func() ai.Hardware, logger *slog.Logger) {
	service.SetJudging(enemstudy.Judging{
		Hardware: hardware,
		Runner:   &judge.Runner{Client: completer, Timeout: enemJudgeTimeout, Logger: logger},
		Installed: func(ctx context.Context) ([]string, error) {
			return runtime.NewPuller().ListInstalled(ctx)
		},
	})
}

// ENEMJudgeStatus says whether ENEM questions written by modelID need a judge
// model and whether it is downloaded, so the UI can offer the download.
func (a *App) ENEMJudgeStatus(modelID string) (enemstudy.JudgeStatus, error) {
	return a.enemStudy.JudgeStatus(context.Background(), modelID)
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

func (a *App) ListENEMDerivedQuestions(noteID int64) ([]enemstudy.DerivedQuestion, error) {
	return a.enemStudy.ListUsable(noteID)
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

// chatModelFor routes Socratic mode to the Socratic model by default when
// installed, honors an explicit non-Socratic model chosen in the picker, and
// falls back to the selected general chat model if the Socratic model is not
// installed.
func (a *App) chatModelFor(mode, selected string) (string, error) {
	if mode != socratic.Mode {
		return selected, nil
	}
	modelID, err := socratic.ChatModel(mode, selected, a.installedModels())
	if err != nil || modelID != "" {
		return modelID, err
	}
	fallback, err := a.SelectedChatModel()
	if err != nil {
		return selected, nil
	}
	return strings.TrimSpace(fallback), nil
}

// summaryModelFor returns the model used by chatmemory compaction. The
// fine-tuned Socratic model always replies with a Socratic question rather than
// a bullet summary, so compaction uses the user's selected general chat model
// (or skips compaction when none is available).
func (a *App) summaryModelFor(modelID string) string {
	if !socratic.IsModel(modelID) {
		return modelID
	}
	selected, err := a.SelectedChatModel()
	if err != nil {
		return ""
	}
	selected = strings.TrimSpace(selected)
	if selected == "" || socratic.IsModel(selected) {
		return ""
	}
	return selected
}
