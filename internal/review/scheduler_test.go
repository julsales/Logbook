package review

import (
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

func TestSchedulerPayloadRoundTrip(t *testing.T) {
	scheduler := NewScheduler()
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	payload := scheduler.NewPayload(7, now)
	raw, err := encodePayload(payload.FlashcardID, payload.Card)
	if err != nil {
		t.Fatalf("encodePayload() error = %v", err)
	}
	parsed, err := scheduler.ParsePayload(raw)
	if err != nil {
		t.Fatalf("ParsePayload() error = %v", err)
	}
	if parsed.FlashcardID != 7 {
		t.Fatalf("parsed.FlashcardID = %d, want 7", parsed.FlashcardID)
	}
	if parsed.Card.State != fsrs.New {
		t.Fatalf("parsed.Card.State = %v, want New", parsed.Card.State)
	}
}

func TestSchedulerDesiredRetention(t *testing.T) {
	scheduler := NewScheduler()
	if scheduler.fsrs.RequestRetention != 0.9 {
		t.Fatalf("RequestRetention = %v, want 0.9", scheduler.fsrs.RequestRetention)
	}
}

func TestParseRatingRejectsInvalid(t *testing.T) {
	if _, err := parseRating("invalid"); err == nil {
		t.Fatal("parseRating() error = nil, want ErrInvalidRating")
	}
}
