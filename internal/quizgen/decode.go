package quizgen

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"logbook/internal/quizzes"
)

// MaxItemsPerType is the most questions of one type a generation keeps.
const MaxItemsPerType = 10

var ErrNoValidItems = errors.New("the model returned no usable questions")

// Rejection says why one returned item was dropped. Reason never quotes the item.
type Rejection struct {
	Index  int    `json:"index"`
	Reason string `json:"reason"`
}

type Decoded struct {
	Items    []quizzes.ItemInput
	Rejected []Rejection
}

type rawAlternative struct {
	Text    string `json:"text"`
	Correct bool   `json:"correct"`
}

// DecodeItems reads the questions of one type from cleaned JSON: an object
// with a "questions" (or "items") array, or the array itself. Each item is
// checked on its own; a malformed item is rejected and the valid ones are
// kept. It fails with ErrNoValidItems when none is left.
func DecodeItems(itemType quizzes.ItemType, payload []byte) (Decoded, error) {
	list, err := questionList(payload)
	if err != nil {
		return Decoded{}, err
	}
	decoded := Decoded{Items: []quizzes.ItemInput{}, Rejected: []Rejection{}}
	seen := map[string]bool{}
	for i, raw := range list {
		item, err := decodeItem(itemType, raw)
		if err == nil && seen[promptKey(item.Prompt)] {
			err = errors.New("question repeats another")
		}
		if err == nil && len(decoded.Items) >= MaxItemsPerType {
			err = errors.New("more questions than asked for")
		}
		if err != nil {
			decoded.Rejected = append(decoded.Rejected, Rejection{Index: i, Reason: err.Error()})
			continue
		}
		seen[promptKey(item.Prompt)] = true
		decoded.Items = append(decoded.Items, item)
	}
	if len(decoded.Items) == 0 {
		return decoded, fmt.Errorf("%w (%d rejected)", ErrNoValidItems, len(decoded.Rejected))
	}
	return decoded, nil
}

func questionList(payload []byte) ([]json.RawMessage, error) {
	var list []json.RawMessage
	if err := json.Unmarshal(payload, &list); err == nil {
		return list, nil
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoValidItems, ErrMalformedJSON)
	}
	for _, key := range []string{"questions", "items"} {
		if raw, ok := object[key]; ok {
			if err := json.Unmarshal(raw, &list); err == nil {
				return list, nil
			}
		}
	}
	return nil, fmt.Errorf("%w: no question list", ErrNoValidItems)
}

func decodeItem(itemType quizzes.ItemType, raw json.RawMessage) (quizzes.ItemInput, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return quizzes.ItemInput{}, errors.New("question is not an object")
	}
	input := quizzes.ItemInput{Type: itemType}
	var err error
	if input.Prompt, err = stringField(fields, "prompt", true); err != nil {
		return quizzes.ItemInput{}, err
	}
	if input.Explanation, err = stringField(fields, "explanation", false); err != nil {
		return quizzes.ItemInput{}, err
	}
	switch itemType {
	case quizzes.ItemTyped:
		if input.Answer, err = stringField(fields, "answer", true); err != nil {
			return quizzes.ItemInput{}, err
		}
	case quizzes.ItemMultipleChoice:
		if input.Alternatives, err = alternativesField(fields); err != nil {
			return quizzes.ItemInput{}, err
		}
	}
	return quizzes.ValidateGenerated(input)
}

func stringField(fields map[string]json.RawMessage, name string, required bool) (string, error) {
	raw, ok := fields[name]
	if !ok || string(raw) == "null" {
		if required {
			return "", fmt.Errorf("%s is missing", name)
		}
		return "", nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("%s must be a string", name)
	}
	return value, nil
}

func alternativesField(fields map[string]json.RawMessage) ([]quizzes.Alternative, error) {
	raw, ok := fields["alternatives"]
	if !ok {
		return nil, errors.New("alternatives are missing")
	}
	var list []json.RawMessage
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, errors.New("alternatives must be a list")
	}
	alternatives := make([]quizzes.Alternative, len(list))
	for i, encoded := range list {
		var alternative map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &alternative); err != nil || alternative == nil {
			return nil, errors.New("alternatives must be objects with text and correct")
		}
		var parsed rawAlternative
		if err := json.Unmarshal(alternative["text"], &parsed.Text); err != nil {
			return nil, errors.New("alternatives need a text string")
		}
		if err := json.Unmarshal(alternative["correct"], &parsed.Correct); err != nil {
			return nil, errors.New("alternatives need a correct true or false")
		}
		alternatives[i] = quizzes.Alternative{Text: parsed.Text, Correct: parsed.Correct}
	}
	return alternatives, nil
}

func promptKey(prompt string) string {
	return strings.ToLower(strings.Join(strings.Fields(prompt), " "))
}
