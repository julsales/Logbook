package review

import fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

type Item struct {
	ID          int64     `json:"id"`
	NoteID      int64     `json:"noteId"`
	ItemType    string    `json:"itemType"`
	PayloadJSON string    `json:"payloadJson"`
	DueAt       string    `json:"dueAt"`
	CreatedAt   string    `json:"createdAt"`
	UpdatedAt   string    `json:"updatedAt"`
	FlashcardID int64     `json:"flashcardId,omitempty"`
	State       fsrs.State `json:"state,omitempty"`
}

type DueCard struct {
	ReviewItemID int64  `json:"reviewItemId"`
	FlashcardID  int64  `json:"flashcardId"`
	NoteID       int64  `json:"noteId"`
	Front        string `json:"front"`
	Back         string `json:"back"`
	DueAt        string `json:"dueAt"`
	State        string `json:"state"`
}

type HistoryEntry struct {
	ID           int64  `json:"id"`
	ReviewItemID int64  `json:"reviewItemId"`
	FlashcardID  int64  `json:"flashcardId"`
	Front        string `json:"front"`
	Result       string `json:"result"`
	ReviewedAt   string `json:"reviewedAt"`
	Area         string `json:"area,omitempty"`
}

type RatingPreview struct {
	Rating string `json:"rating"`
	DueAt  string `json:"dueAt"`
}
