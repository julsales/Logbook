package review

import (
	"encoding/json"
	"fmt"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

func encodePayload(flashcardID int64, card fsrs.Card) (string, error) {
	payload := Payload{FlashcardID: flashcardID, Card: card}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode review payload: %w", err)
	}
	return string(raw), nil
}

func decodePayload(raw string) (Payload, error) {
	var payload Payload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return Payload{}, fmt.Errorf("decode review payload: %w", err)
	}
	return payload, nil
}
