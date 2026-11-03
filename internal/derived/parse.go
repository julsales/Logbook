package derived

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	maxQuestionRunes = 600
	maxAnswerRunes   = 400
)

var (
	errNoJSONArray = errors.New("no JSON array in reply")
	thinkBlock     = regexp.MustCompile(`(?s)<think>.*?</think>`)
)

type rawPair struct {
	Pergunta string `json:"pergunta"`
	Resposta string `json:"resposta"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// ParseReply extracts exactly PerBase question-answer pairs from a model reply.
// It tolerates reasoning blocks, code fences, and prose around the JSON array,
// and rejects anything that is not a valid triple.
func ParseReply(reply string) ([]Pair, error) {
	text := thinkBlock.ReplaceAllString(reply, "")
	start := strings.Index(text, "[")
	end := strings.LastIndex(text, "]")
	if start < 0 || end <= start {
		return nil, errNoJSONArray
	}
	var raw []rawPair
	if err := json.Unmarshal([]byte(text[start:end+1]), &raw); err != nil {
		return nil, fmt.Errorf("decode reply: %w", err)
	}
	if len(raw) != PerBase {
		return nil, fmt.Errorf("got %d pairs, want %d", len(raw), PerBase)
	}
	pairs := make([]Pair, 0, PerBase)
	for i, item := range raw {
		pair := Pair{Question: firstNonEmpty(item.Pergunta, item.Question), Answer: firstNonEmpty(item.Resposta, item.Answer)}
		if err := validatePair(pair); err != nil {
			return nil, fmt.Errorf("pair %d: %w", i+1, err)
		}
		pairs = append(pairs, pair)
	}
	return pairs, nil
}

func validatePair(pair Pair) error {
	switch {
	case pair.Question == "":
		return errors.New("empty question")
	case pair.Answer == "":
		return errors.New("empty answer")
	case len([]rune(pair.Question)) > maxQuestionRunes:
		return errors.New("question too long")
	case len([]rune(pair.Answer)) > maxAnswerRunes:
		return errors.New("answer too long")
	default:
		return nil
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
