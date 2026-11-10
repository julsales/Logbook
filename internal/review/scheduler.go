package review

import (
	"fmt"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

const desiredRetention = 0.9

type Payload struct {
	FlashcardID int64     `json:"flashcard_id"`
	Card        fsrs.Card `json:"card"`
}

type Scheduler struct {
	fsrs *fsrs.FSRS
}

func NewScheduler() *Scheduler {
	params := fsrs.DefaultParam()
	params.RequestRetention = desiredRetention
	return &Scheduler{fsrs: fsrs.NewFSRS(params)}
}

func (s *Scheduler) NewPayload(flashcardID int64, now time.Time) Payload {
	return Payload{FlashcardID: flashcardID, Card: fsrs.NewCard(now)}
}

func (s *Scheduler) ParsePayload(raw string) (Payload, error) {
	payload, err := decodePayload(raw)
	if err != nil {
		return Payload{}, err
	}
	if payload.FlashcardID == 0 {
		return Payload{}, fmt.Errorf("review payload missing flashcard_id")
	}
	return payload, nil
}

func (s *Scheduler) DueAt(payload Payload) string {
	return formatDue(payload.Card.Due)
}

func (s *Scheduler) Rate(payload Payload, rating string, now time.Time) (Payload, error) {
	grade, err := parseRating(rating)
	if err != nil {
		return Payload{}, err
	}
	info, err := s.fsrs.Next(payload.Card, now, grade)
	if err != nil {
		return Payload{}, fmt.Errorf("apply fsrs rating: %w", err)
	}
	payload.Card = info.Card
	return payload, nil
}

func (s *Scheduler) Preview(payload Payload, now time.Time) ([]RatingPreview, error) {
	log, err := s.fsrs.Repeat(payload.Card, now)
	if err != nil {
		return nil, fmt.Errorf("preview fsrs ratings: %w", err)
	}
	previews := make([]RatingPreview, 0, 4)
	for _, rating := range []struct {
		name  string
		grade fsrs.Rating
	}{
		{"again", fsrs.Again},
		{"hard", fsrs.Hard},
		{"good", fsrs.Good},
		{"easy", fsrs.Easy},
	} {
		previews = append(previews, RatingPreview{
			Rating: rating.name,
			DueAt:  formatDue(log[rating.grade].Card.Due),
		})
	}
	return previews, nil
}

func parseRating(raw string) (fsrs.Rating, error) {
	switch raw {
	case "again":
		return fsrs.Again, nil
	case "hard":
		return fsrs.Hard, nil
	case "good":
		return fsrs.Good, nil
	case "easy":
		return fsrs.Easy, nil
	default:
		return 0, ErrInvalidRating
	}
}

func ratingName(r fsrs.Rating) string {
	switch r {
	case fsrs.Again:
		return "again"
	case fsrs.Hard:
		return "hard"
	case fsrs.Good:
		return "good"
	case fsrs.Easy:
		return "easy"
	default:
		return "unknown"
	}
}

func stateName(state fsrs.State) string {
	switch state {
	case fsrs.New:
		return "new"
	case fsrs.Learning:
		return "learning"
	case fsrs.Review:
		return "review"
	case fsrs.Relearning:
		return "relearning"
	default:
		return "unknown"
	}
}

func formatDue(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

// Retrievability is FSRS's predicted recall probability for the card at now.
// A card with no review yet has no prediction and returns 0, false.
func (s *Scheduler) Retrievability(card fsrs.Card, now time.Time) (float64, bool) {
	if card.State == fsrs.New || card.LastReview.IsZero() {
		return 0, false
	}
	value, err := s.fsrs.Retrievability(card, now)
	if err != nil {
		return 0, false
	}
	return value, true
}
