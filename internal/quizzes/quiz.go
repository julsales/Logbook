package quizzes

// Kind says where a quiz comes from: the note itself (general) or the ENEM
// sibling-question generator (enem).
type Kind string

const (
	KindGeneral Kind = "general"
	KindENEM    Kind = "enem"
)

// ItemType is the shape of one quiz question.
type ItemType string

const (
	ItemMultipleChoice ItemType = "multiple_choice"
	ItemTyped          ItemType = "typed"
)

const (
	statusDraft = "draft"
	statusSaved = "saved"
)

// Alternative is one option of a multiple-choice item.
type Alternative struct {
	Text    string `json:"text"`
	Correct bool   `json:"correct"`
}

// Quiz is a saved quiz of a note with its items, answers included, for editing.
type Quiz struct {
	ID        int64  `json:"id"`
	NoteID    int64  `json:"noteId"`
	Title     string `json:"title"`
	Kind      Kind   `json:"kind"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Items     []Item `json:"items"`
}

// QuizSummary is one row of a note's quiz list.
type QuizSummary struct {
	ID                  int64  `json:"id"`
	NoteID              int64  `json:"noteId"`
	Title               string `json:"title"`
	Kind                Kind   `json:"kind"`
	CreatedAt           string `json:"createdAt"`
	UpdatedAt           string `json:"updatedAt"`
	ItemCount           int    `json:"itemCount"`
	MultipleChoiceCount int    `json:"multipleChoiceCount"`
	TypedCount          int    `json:"typedCount"`
	AttemptCount        int    `json:"attemptCount"`
	// LastScore and LastTotal come from the newest completed attempt; both
	// are 0 when the quiz was never completed.
	LastScore       int    `json:"lastScore"`
	LastTotal       int    `json:"lastTotal"`
	LastCompletedAt string `json:"lastCompletedAt"`
}

// Origin of an ENEM quiz question, so the student sees whether it is the
// exam's own or one the local model wrote. Empty for other questions.
const (
	OriginENEM      = "enem"
	OriginGenerated = "generated"
)

// Item is one question of a quiz. A multiple-choice item has 2 to 5
// alternatives with exactly one correct, and Answer repeats the correct
// alternative's text; a typed item has Answer and no alternatives.
type Item struct {
	ID           int64         `json:"id"`
	QuizID       int64         `json:"quizId"`
	Type         ItemType      `json:"type"`
	Prompt       string        `json:"prompt"`
	Alternatives []Alternative `json:"alternatives"`
	Answer       string        `json:"answer"`
	Explanation  string        `json:"explanation"`
	// Area is the ENEM area of an ENEM item; empty otherwise.
	Area string `json:"area,omitempty"`
	// Origin is OriginENEM or OriginGenerated for an ENEM item; empty otherwise.
	Origin    string `json:"origin,omitempty"`
	SortOrder int    `json:"sortOrder"`
}

// ItemInput creates or replaces an item. Answer is ignored for multiple choice.
type ItemInput struct {
	Type         ItemType      `json:"type"`
	Prompt       string        `json:"prompt"`
	Alternatives []Alternative `json:"alternatives"`
	Answer       string        `json:"answer"`
	Explanation  string        `json:"explanation"`
	Area         string        `json:"area,omitempty"`
	// Origin is set by generation; editing an item keeps the stored one.
	Origin string `json:"origin,omitempty"`
}

// DraftPreview shows a generated quiz before it is saved: the questions and
// their types, never which alternative is correct, the typed answers or the
// explanations.
type DraftPreview struct {
	QuizID int64         `json:"quizId"`
	NoteID int64         `json:"noteId"`
	Title  string        `json:"title"`
	Kind   Kind          `json:"kind"`
	Items  []PreviewItem `json:"items"`
}

type PreviewItem struct {
	ID           int64    `json:"id"`
	Type         ItemType `json:"type"`
	Prompt       string   `json:"prompt"`
	Alternatives []string `json:"alternatives"`
	Area         string   `json:"area,omitempty"`
	Origin       string   `json:"origin,omitempty"`
}

type Attempt struct {
	ID int64 `json:"id"`
	// QuizID is the quiz this attempt ran.
	QuizID      int64      `json:"quizId"`
	NoteID      int64      `json:"noteId"`
	Score       int        `json:"score"`
	Total       int        `json:"total"`
	CompletedAt string     `json:"completedAt"`
	Questions   []Question `json:"questions,omitempty"`
}

// Question is one question of an attempt, a snapshot of the item when the
// attempt started, with the student's answer and its result.
type Question struct {
	ID           int64         `json:"id"`
	AttemptID    int64         `json:"attemptId"`
	ItemID       int64         `json:"itemId,omitempty"`
	Type         ItemType      `json:"type"`
	Prompt       string        `json:"prompt"`
	Alternatives []Alternative `json:"alternatives"`
	Answer       string        `json:"answer"`
	Explanation  string        `json:"explanation,omitempty"`
	UserAnswer   string        `json:"userAnswer,omitempty"`
	// ChosenIndex is the chosen alternative of a multiple-choice question, -1 before an answer.
	ChosenIndex int  `json:"chosenIndex"`
	Correct     bool `json:"correct"`
	SortOrder   int  `json:"sortOrder"`
	// Area is the ENEM area of a derived question; empty for note quizzes.
	Area   string `json:"area,omitempty"`
	Origin string `json:"origin,omitempty"`
}

// AttemptView starts an attempt without revealing any answer.
type AttemptView struct {
	Attempt   Attempt        `json:"attempt"`
	Questions []QuestionView `json:"questions"`
}

type QuestionView struct {
	ID           int64    `json:"id"`
	AttemptID    int64    `json:"attemptId"`
	Type         ItemType `json:"type"`
	Prompt       string   `json:"prompt"`
	Alternatives []string `json:"alternatives"`
	SortOrder    int      `json:"sortOrder"`
	Area         string   `json:"area,omitempty"`
	Origin       string   `json:"origin,omitempty"`
}

// StartResult is the earlier one-step start (offline note quiz, chat quiz,
// derived ENEM questions): the quiz is saved and its attempt starts at once.
type StartResult struct {
	Attempt   Attempt    `json:"attempt"`
	Questions []Question `json:"questions"`
}
