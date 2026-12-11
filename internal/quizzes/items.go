package quizzes

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MinAlternatives     = 2
	MaxAlternatives     = 5
	MaxPromptRunes      = 2000
	MaxAlternativeRunes = 500
	MaxAnswerRunes      = 500
	MaxExplanationRunes = 2000
	MaxTitleRunes       = 200
	// minLeakRunes keeps a very short correct alternative ("Sim", "2") from
	// counting as a leak just because it appears inside a longer word.
	minLeakRunes = 4
)

var (
	ErrUnknownItemType      = errors.New("question type must be multiple_choice or typed")
	ErrEmptyPrompt          = errors.New("question is empty")
	ErrEmptyAnswer          = errors.New("typed question has no answer")
	ErrAlternativeCount     = fmt.Errorf("multiple-choice question needs %d to %d alternatives", MinAlternatives, MaxAlternatives)
	ErrEmptyAlternative     = errors.New("alternative is empty")
	ErrDuplicateAlternative = errors.New("alternative repeats another")
	ErrCorrectCount         = errors.New("multiple-choice question needs exactly one correct alternative")
	ErrItemTooLong          = errors.New("question text is too long")
	ErrAnswerInPrompt       = errors.New("answer appears in the question")
)

// NormalizeItem trims an item and checks its shape. It is the rule for both
// manual editing and generated items.
func NormalizeItem(input ItemInput) (ItemInput, error) {
	out := ItemInput{
		Type:        input.Type,
		Prompt:      strings.TrimSpace(input.Prompt),
		Explanation: strings.TrimSpace(input.Explanation),
		Area:        strings.TrimSpace(input.Area),
		Origin:      input.Origin,
	}
	if out.Origin != "" && out.Origin != OriginENEM && out.Origin != OriginGenerated {
		return ItemInput{}, fmt.Errorf("unknown question origin %q", out.Origin)
	}
	if out.Prompt == "" {
		return ItemInput{}, ErrEmptyPrompt
	}
	if tooLong(out.Prompt, MaxPromptRunes) || tooLong(out.Explanation, MaxExplanationRunes) {
		return ItemInput{}, ErrItemTooLong
	}
	switch input.Type {
	case ItemTyped:
		out.Answer = strings.TrimSpace(input.Answer)
		out.Alternatives = []Alternative{}
		if out.Answer == "" {
			return ItemInput{}, ErrEmptyAnswer
		}
		if tooLong(out.Answer, MaxAnswerRunes) {
			return ItemInput{}, ErrItemTooLong
		}
		return out, nil
	case ItemMultipleChoice:
		alternatives, correct, err := normalizeAlternatives(input.Alternatives)
		if err != nil {
			return ItemInput{}, err
		}
		out.Alternatives = alternatives
		out.Answer = alternatives[correct].Text
		return out, nil
	default:
		return ItemInput{}, ErrUnknownItemType
	}
}

func normalizeAlternatives(input []Alternative) ([]Alternative, int, error) {
	if len(input) < MinAlternatives || len(input) > MaxAlternatives {
		return nil, 0, ErrAlternativeCount
	}
	out := make([]Alternative, len(input))
	seen := make(map[string]bool, len(input))
	correct := -1
	for i, alternative := range input {
		text := strings.TrimSpace(alternative.Text)
		switch {
		case text == "":
			return nil, 0, ErrEmptyAlternative
		case tooLong(text, MaxAlternativeRunes):
			return nil, 0, ErrItemTooLong
		case seen[normalizeAnswer(text)]:
			return nil, 0, ErrDuplicateAlternative
		}
		seen[normalizeAnswer(text)] = true
		if alternative.Correct {
			if correct >= 0 {
				return nil, 0, ErrCorrectCount
			}
			correct = i
		}
		out[i] = Alternative{Text: text, Correct: alternative.Correct}
	}
	if correct < 0 {
		return nil, 0, ErrCorrectCount
	}
	return out, correct, nil
}

// ValidateGenerated applies NormalizeItem and rejects an item whose answer
// can be read from its own question, the extra rule for model output.
func ValidateGenerated(input ItemInput) (ItemInput, error) {
	item, err := NormalizeItem(input)
	if err != nil {
		return ItemInput{}, err
	}
	if item.Type == ItemMultipleChoice && utf8.RuneCountInString(normalizeAnswer(item.Answer)) < minLeakRunes {
		return item, nil
	}
	if answerAppearsInPrompt(item.Prompt, item.Answer) {
		return ItemInput{}, ErrAnswerInPrompt
	}
	return item, nil
}

func tooLong(value string, max int) bool {
	return utf8.RuneCountInString(value) > max
}

func normalizeTitle(title string) (string, error) {
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		return "", errors.New("quiz title is empty")
	}
	if tooLong(title, MaxTitleRunes) {
		return "", errors.New("quiz title is too long")
	}
	return title, nil
}

// promptKey is a question's text with case, spacing and punctuation
// ignored, so a question repeated word for word has the same key.
func promptKey(prompt string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(prompt) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		default:
			space = true
		}
	}
	return b.String()
}

// SamePrompt reports whether two questions are the same word for word.
func SamePrompt(a, b string) bool {
	return promptKey(a) == promptKey(b)
}
