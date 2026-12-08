package review

import "errors"

var (
	ErrInvalidRating      = errors.New("invalid review rating")
	ErrReviewItemNotFound = errors.New("review item not found")
	ErrNoteNotFound       = errors.New("note not found")
)
