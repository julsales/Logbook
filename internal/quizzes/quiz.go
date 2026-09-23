package quizzes

type Attempt struct {
	ID          int64      `json:"id"`
	NoteID      int64      `json:"noteId"`
	Score       int        `json:"score"`
	Total       int        `json:"total"`
	CompletedAt string     `json:"completedAt"`
	Questions   []Question `json:"questions,omitempty"`
}

type Question struct {
	ID         int64  `json:"id"`
	AttemptID  int64  `json:"attemptId"`
	Prompt     string `json:"prompt"`
	Answer     string `json:"answer"`
	UserAnswer string `json:"userAnswer,omitempty"`
	Correct    bool   `json:"correct"`
	SortOrder  int    `json:"sortOrder"`
}

type StartResult struct {
	Attempt   Attempt    `json:"attempt"`
	Questions []Question `json:"questions"`
}
