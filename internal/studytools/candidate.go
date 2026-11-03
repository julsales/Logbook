package studytools

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	MinItems        = 3
	MaxItems        = 10
	MaxInputBytes   = 64 * 1024
	MaxPayloadBytes = 64 * 1024
	MaxItemBytes    = 16 * 1024
)

type Kind string

const (
	KindFlashcards Kind = "flashcards"
	KindQuiz       Kind = "quiz"
)

// Item uses front/back for flashcards and prompt/answer for quizzes.
// Keeping one typed item lets both protocol adapters share the application seam.
type Item struct {
	Front  string `json:"front,omitempty"`
	Back   string `json:"back,omitempty"`
	Prompt string `json:"prompt,omitempty"`
	Answer string `json:"answer,omitempty"`
}

type Candidate struct {
	Kind  Kind   `json:"kind"`
	Items []Item `json:"items"`
}

// dedupeKey compares the two fields of an item without joining them, so a
// NUL byte inside either field cannot make two different items look identical.
type dedupeKey struct {
	left  string
	right string
}

var (
	ErrUnknownKind      = errors.New("unknown study candidate kind")
	ErrInvalidItemCount = errors.New("study candidate must contain 3 to 10 items")
	ErrDuplicateOnly    = errors.New("study candidate contains only duplicate items")
	ErrInvalidPayload   = errors.New("invalid study candidate payload")
	ErrPayloadTooLarge  = errors.New("study candidate payload is too large")
	ErrInputTooLarge    = errors.New("study candidate input is too large")
	ErrEmptyItem        = errors.New("study candidate item is empty")
)

// ValidateCandidate checks the candidate without returning a normalized copy.
func ValidateCandidate(candidate Candidate) error {
	_, err := NormalizeCandidate(candidate)
	return err
}

func ValidateInput(input string) error {
	if len([]byte(input)) > MaxInputBytes {
		return ErrInputTooLarge
	}
	return nil
}

// DecodeCandidate strictly decodes the allowlisted JSON contract.
func DecodeCandidate(payload []byte) (Candidate, error) {
	if len(payload) > MaxPayloadBytes {
		return Candidate{}, ErrPayloadTooLarge
	}
	var raw struct {
		Kind  string            `json:"kind"`
		Items []json.RawMessage `json:"items"`
	}
	if err := decodeStrict(payload, &raw); err != nil {
		return Candidate{}, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}
	candidate := Candidate{Kind: Kind(raw.Kind), Items: make([]Item, 0, len(raw.Items))}
	for _, encoded := range raw.Items {
		if len(encoded) > MaxItemBytes {
			return Candidate{}, ErrPayloadTooLarge
		}
		var item Item
		if err := decodeStrict(encoded, &item); err != nil {
			return Candidate{}, fmt.Errorf("%w: %v", ErrInvalidPayload, err)
		}
		candidate.Items = append(candidate.Items, item)
	}
	normalized, err := NormalizeCandidate(candidate)
	if err != nil {
		// Keep the decoded, bounded candidate available to callers that need to
		// distinguish a valid shape from a domain validation failure. Callers
		// must still treat the error as a rejection and never persist it.
		return candidate, err
	}
	return normalized, nil
}

func decodeStrict(payload []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("multiple JSON values")
	}
	return nil
}

// NormalizeCandidate trims text, removes repeated items, and validates the
// bounded domain contract before any durable state is touched.
func NormalizeCandidate(candidate Candidate) (Candidate, error) {
	switch candidate.Kind {
	case KindFlashcards, KindQuiz:
	default:
		return Candidate{}, ErrUnknownKind
	}
	if len(candidate.Items) < MinItems || len(candidate.Items) > MaxItems {
		return Candidate{}, ErrInvalidItemCount
	}

	seen := make(map[dedupeKey]struct{}, len(candidate.Items))
	items := make([]Item, 0, len(candidate.Items))
	for _, item := range candidate.Items {
		item.Front = strings.TrimSpace(item.Front)
		item.Back = strings.TrimSpace(item.Back)
		item.Prompt = strings.TrimSpace(item.Prompt)
		item.Answer = strings.TrimSpace(item.Answer)
		if len([]byte(item.Front)) > MaxItemBytes || len([]byte(item.Back)) > MaxItemBytes || len([]byte(item.Prompt)) > MaxItemBytes || len([]byte(item.Answer)) > MaxItemBytes {
			return Candidate{}, ErrPayloadTooLarge
		}
		var key dedupeKey
		switch candidate.Kind {
		case KindFlashcards:
			if item.Front == "" || item.Back == "" || item.Prompt != "" || item.Answer != "" {
				return Candidate{}, ErrEmptyItem
			}
			key = dedupeKey{left: item.Front, right: item.Back}
		case KindQuiz:
			if item.Prompt == "" || item.Answer == "" || item.Front != "" || item.Back != "" {
				return Candidate{}, ErrEmptyItem
			}
			key = dedupeKey{left: item.Prompt, right: item.Answer}
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, item)
	}
	if len(items) == 1 {
		return Candidate{}, ErrDuplicateOnly
	}
	if len(items) < MinItems || len(items) > MaxItems {
		return Candidate{}, ErrInvalidItemCount
	}
	candidate.Items = items
	payload, err := json.Marshal(candidate)
	if err != nil || len(payload) > MaxPayloadBytes {
		return Candidate{}, ErrPayloadTooLarge
	}
	return candidate, nil
}
