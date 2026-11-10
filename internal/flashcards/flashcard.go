package flashcards

// Flashcard is an editable study card attached to a note.
type Flashcard struct {
	ID           int64  `json:"id"`
	NoteID       int64  `json:"note_id"`
	Front        string `json:"front"`
	Back         string `json:"back"`
	SortOrder    int    `json:"sort_order"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	ReviewItemID int64  `json:"review_item_id,omitempty"`
	// ENEM origin of a card created from a derived question (RF07); empty otherwise.
	ENEMArea           string `json:"enem_area,omitempty"`
	ENEMBaseQuestionID string `json:"enem_base_question_id,omitempty"`
}
