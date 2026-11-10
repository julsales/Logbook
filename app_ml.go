package main

// ML track (specs/features/ml-track.md): the Wails methods of the optional
// ENEM pack. Every ML feature the app exposes goes through this file; the
// production code lives under internal/ml/.

import (
	"logbook/internal/flashcards"
	"logbook/internal/ml/enem"
	"logbook/internal/ml/enemstudy"
	"logbook/internal/ml/studystats"
	"logbook/internal/platform"
	"logbook/internal/quizzes"
)

// StudyIndicators reports retention, retrievability and ENEM quiz accuracy per
// area plus the FSRS log loss over the student's real reviews (RF12).
func (a *App) StudyIndicators() (studystats.Report, error) {
	return a.studystats.Report()
}

func (a *App) ENEMDatasetStatus() (enemstudy.Status, error) {
	return a.enemStudy.DatasetStatus()
}

// StartENEMPackDownload installs the ENEM pack: it downloads maritaca-ai/enem
// into the app data folder and imports/embeds it in one background job.
// Progress arrives through operation:progress / operation:done and
// enem:import:done.
func (a *App) StartENEMPackDownload() (string, error) {
	dir, err := platform.AppDataPath("ml", "enem")
	if err != nil {
		return "", err
	}
	return a.enemStudy.StartDownload(enem.Downloader{}, dir)
}

// StartENEMDatasetImport is the offline alternative to the download: it asks for the dataset folder with the native picker
// and imports/embeds it in a background job. Progress arrives through
// operation:progress / operation:done and enem:import:done.
func (a *App) StartENEMDatasetImport() (string, error) {
	dir, err := platform.PickENEMDatasetFolder(a.ctx)
	if err != nil || dir == "" {
		return "", err
	}
	return a.enemStudy.StartImport(dir)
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
