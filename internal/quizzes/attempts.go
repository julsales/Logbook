package quizzes

import (
	"errors"
	"strings"
)

// StartAttempt starts a saved quiz. The view carries no answers; each answer
// is checked when it is submitted.
func (s *Service) StartAttempt(quizID int64) (AttemptView, error) {
	var view AttemptView
	err := s.inTx(func(repo *repository) error {
		quiz, err := s.getQuiz(repo, quizID)
		if err != nil {
			return err
		}
		attempt, questions, err := startAttempt(repo, quiz)
		if err != nil {
			return err
		}
		view = AttemptView{Attempt: attempt, Questions: make([]QuestionView, len(questions))}
		for i, q := range questions {
			view.Questions[i] = QuestionView{ID: q.ID, AttemptID: q.AttemptID, Type: q.Type, Prompt: q.Prompt, Alternatives: alternativeTexts(q.Alternatives), SortOrder: q.SortOrder, Area: q.Area}
		}
		return nil
	})
	return view, err
}

func startAttempt(repo *repository, quiz Quiz) (Attempt, []Question, error) {
	if len(quiz.Items) == 0 {
		return Attempt{}, nil, errors.New("this quiz has no questions yet")
	}
	attempt, err := repo.createAttempt(quiz.NoteID, quiz.ID, len(quiz.Items))
	if err != nil {
		return Attempt{}, nil, err
	}
	questions := make([]Question, 0, len(quiz.Items))
	for order, item := range quiz.Items {
		question, err := repo.insertQuestion(attempt.ID, item, order)
		if err != nil {
			return Attempt{}, nil, err
		}
		questions = append(questions, question)
	}
	return attempt, questions, nil
}

// SubmitAnswer checks a typed answer with the quiz normalisation (case and
// spacing do not matter).
func (s *Service) SubmitAnswer(attemptID, questionID int64, userAnswer string) (Question, error) {
	repo, err := s.repo()
	if err != nil {
		return Question{}, err
	}
	target, err := findQuestion(repo, attemptID, questionID)
	if err != nil {
		return Question{}, err
	}
	if target.Type == ItemMultipleChoice {
		return Question{}, ErrWrongQuestionType
	}
	target.Correct = answersMatch(target.Answer, userAnswer)
	target.UserAnswer = strings.TrimSpace(userAnswer)
	if err := repo.saveAnswer(questionID, userAnswer, -1, target.Correct); err != nil {
		return Question{}, err
	}
	return target, nil
}

// SubmitChoice checks the chosen alternative (0-based) of a multiple-choice question.
func (s *Service) SubmitChoice(attemptID, questionID int64, choice int) (Question, error) {
	repo, err := s.repo()
	if err != nil {
		return Question{}, err
	}
	target, err := findQuestion(repo, attemptID, questionID)
	if err != nil {
		return Question{}, err
	}
	if target.Type != ItemMultipleChoice {
		return Question{}, ErrWrongQuestionType
	}
	if choice < 0 || choice >= len(target.Alternatives) {
		return Question{}, errors.New("choose one of the alternatives")
	}
	target.ChosenIndex = choice
	target.UserAnswer = target.Alternatives[choice].Text
	target.Correct = target.Alternatives[choice].Correct
	if err := repo.saveAnswer(questionID, target.UserAnswer, choice, target.Correct); err != nil {
		return Question{}, err
	}
	return target, nil
}

func findQuestion(repo *repository, attemptID, questionID int64) (Question, error) {
	questions, err := repo.listQuestions(attemptID)
	if err != nil {
		return Question{}, err
	}
	for _, question := range questions {
		if question.ID == questionID {
			return question, nil
		}
	}
	return Question{}, ErrItemNotFound
}

// Complete scores the attempt and returns it with every question and result.
func (s *Service) Complete(attemptID int64) (Attempt, error) {
	repo, err := s.repo()
	if err != nil {
		return Attempt{}, err
	}
	questions, err := repo.listQuestions(attemptID)
	if err != nil {
		return Attempt{}, err
	}
	score := 0
	for _, question := range questions {
		if question.Correct {
			score++
		}
	}
	attempt, err := repo.completeAttempt(attemptID, score)
	if err != nil {
		return Attempt{}, err
	}
	attempt.Questions = questions
	return attempt, nil
}

// GetAttempt returns an attempt with its questions, answers and results.
func (s *Service) GetAttempt(attemptID int64) (Attempt, error) {
	repo, err := s.repo()
	if err != nil {
		return Attempt{}, err
	}
	attempt, err := repo.getAttempt(attemptID)
	if err != nil {
		return Attempt{}, err
	}
	if attempt.Questions, err = repo.listQuestions(attemptID); err != nil {
		return Attempt{}, err
	}
	return attempt, nil
}

// ListAttempts lists every attempt of a note, newest first.
func (s *Service) ListAttempts(noteID int64) ([]Attempt, error) {
	repo, err := s.repo()
	if err != nil {
		return nil, err
	}
	return repo.listAttempts("note_id", noteID)
}

// ListQuizAttempts lists the attempts of one quiz, newest first.
func (s *Service) ListQuizAttempts(quizID int64) ([]Attempt, error) {
	repo, err := s.repo()
	if err != nil {
		return nil, err
	}
	return repo.listAttempts("quiz_id", quizID)
}
