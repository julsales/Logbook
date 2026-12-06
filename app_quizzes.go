package main

// Quizzes (ADR 0050): a quiz is a saved artifact of a note, edited like
// flashcards, generated as a draft that the user confirms, and run as attempts.

import (
	"logbook/internal/quizgen"
	"logbook/internal/quizzes"
)

// ListQuizzes lists the note's saved quizzes, newest first. Drafts are left out.
func (a *App) ListQuizzes(noteID int64) ([]quizzes.QuizSummary, error) {
	return a.quizzes.ListQuizzes(noteID)
}

// GetQuiz returns a saved quiz with its items and answers, for editing.
func (a *App) GetQuiz(quizID int64) (quizzes.Quiz, error) {
	return a.quizzes.GetQuiz(quizID)
}

func (a *App) CreateQuiz(noteID int64, title string) (quizzes.Quiz, error) {
	return a.quizzes.CreateQuiz(noteID, title)
}

func (a *App) RenameQuiz(quizID int64, title string) (quizzes.Quiz, error) {
	return a.quizzes.RenameQuiz(quizID, title)
}

// DeleteQuiz deletes the quiz with its items and attempts.
func (a *App) DeleteQuiz(quizID int64) error {
	return a.quizzes.DeleteQuiz(quizID)
}

func (a *App) AddQuizItem(quizID int64, input quizzes.ItemInput) (quizzes.Item, error) {
	return a.quizzes.AddItem(quizID, input)
}

func (a *App) UpdateQuizItem(itemID int64, input quizzes.ItemInput) (quizzes.Item, error) {
	return a.quizzes.UpdateItem(itemID, input)
}

func (a *App) DeleteQuizItem(itemID int64) error {
	return a.quizzes.DeleteItem(itemID)
}

// ReorderQuizItems sets the item order; itemIDs lists every item of the quiz once.
func (a *App) ReorderQuizItems(quizID int64, itemIDs []int64) error {
	return a.quizzes.ReorderItems(quizID, itemIDs)
}

// QuizGenerationStatus says whether ENEM quizzes can be generated (the ENEM
// model is installed) and, if not, what to tell the user.
func (a *App) QuizGenerationStatus() quizgen.Status {
	return a.quizgen.Status()
}

// StartQuizGeneration generates a quiz draft in a background job. The draft
// preview arrives through quiz:generation:done, failures through
// quiz:generation:error; progress through operation:progress.
func (a *App) StartQuizGeneration(req quizgen.Request) (string, error) {
	return a.quizgen.StartGeneration(req)
}

// GetQuizDraft shows a generated draft again: questions and types, no answers.
func (a *App) GetQuizDraft(quizID int64) (quizzes.DraftPreview, error) {
	return a.quizzes.DraftPreview(quizID)
}

// ConfirmQuizDraft saves a generated draft as a quiz of its note.
func (a *App) ConfirmQuizDraft(quizID int64) (quizzes.QuizSummary, error) {
	return a.quizzes.ConfirmDraft(quizID)
}

// DismissQuizDraft deletes a generated draft.
func (a *App) DismissQuizDraft(quizID int64) error {
	return a.quizzes.DismissDraft(quizID)
}

// StartQuizAttempt starts a saved quiz; the questions come without answers.
func (a *App) StartQuizAttempt(quizID int64) (quizzes.AttemptView, error) {
	return a.quizzes.StartAttempt(quizID)
}

// SubmitQuizAnswer checks a typed answer.
func (a *App) SubmitQuizAnswer(attemptID int64, questionID int64, userAnswer string) (quizzes.Question, error) {
	return a.quizzes.SubmitAnswer(attemptID, questionID, userAnswer)
}

// SubmitQuizChoice checks the chosen alternative (0-based) of a multiple-choice question.
func (a *App) SubmitQuizChoice(attemptID int64, questionID int64, choice int) (quizzes.Question, error) {
	return a.quizzes.SubmitChoice(attemptID, questionID, choice)
}

func (a *App) CompleteQuiz(attemptID int64) (quizzes.Attempt, error) {
	return a.quizzes.Complete(attemptID)
}

// GetQuizAttempt returns an attempt with its questions, answers and results.
func (a *App) GetQuizAttempt(attemptID int64) (quizzes.Attempt, error) {
	return a.quizzes.GetAttempt(attemptID)
}

// ListQuizAttempts lists every attempt of the note, newest first.
func (a *App) ListQuizAttempts(noteID int64) ([]quizzes.Attempt, error) {
	return a.quizzes.ListAttempts(noteID)
}

func (a *App) ListQuizAttemptsForQuiz(quizID int64) ([]quizzes.Attempt, error) {
	return a.quizzes.ListQuizAttempts(quizID)
}

// StartQuiz saves the offline fill-in-the-blank quiz of the note and starts it.
func (a *App) StartQuiz(noteID int64) (quizzes.StartResult, error) {
	return a.quizzes.Start(noteID)
}
