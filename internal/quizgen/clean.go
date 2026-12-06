// Package quizgen generates quiz drafts from a note with a local model. Each
// question type has its own JSON schema and call; the replies are cleaned and
// validated item by item before a draft is stored for the user to confirm.
package quizgen

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

// maxOpeners bounds how many "{" or "[" positions CleanJSON tries.
const maxOpeners = 64

var (
	ErrNoJSON        = errors.New("the model reply has no JSON")
	ErrMalformedJSON = errors.New("the model reply is not valid JSON")

	thinkBlock = regexp.MustCompile(`(?s)<think>.*?</think>`)
	smartQuote = strings.NewReplacer("\u201c", `"`, "\u201d", `"`, "\u201e", `"`, "\u201f", `"`)
)

// CleanJSON finds the JSON object or array in a model reply. It drops
// reasoning blocks, code fences and prose around the JSON. When the JSON does
// not parse, it repairs only what has one reading: trailing commas before a
// closing bracket, and typographic double quotes when the reply uses no
// straight double quote at all. Anything else fails.
func CleanJSON(reply string) ([]byte, error) {
	text := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(thinkBlock.ReplaceAllString(reply, "")), "\ufeff"))
	tried := 0
	for i := 0; i < len(text) && tried < maxOpeners; i++ {
		if text[i] != '{' && text[i] != '[' {
			continue
		}
		tried++
		if value, ok := firstValue(text[i:]); ok {
			return value, nil
		}
		if value, ok := repaired(text[i:]); ok {
			return value, nil
		}
	}
	if tried == 0 {
		return nil, ErrNoJSON
	}
	return nil, ErrMalformedJSON
}

// firstValue decodes the JSON value at the start of text and ignores what follows.
func firstValue(text string) ([]byte, bool) {
	var raw json.RawMessage
	if err := json.NewDecoder(strings.NewReader(text)).Decode(&raw); err != nil {
		return nil, false
	}
	return raw, true
}

func repaired(text string) ([]byte, bool) {
	if value, ok := firstValue(dropTrailingCommas(text)); ok {
		return value, true
	}
	if strings.Contains(text, `"`) {
		return nil, false
	}
	return firstValue(dropTrailingCommas(smartQuote.Replace(text)))
}

// dropTrailingCommas removes a comma outside strings when only whitespace
// separates it from a closing bracket.
func dropTrailingCommas(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	inString, escaped := false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case inString:
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
		case c == '"':
			inString = true
		case c == ',' && closesNext(text[i+1:]):
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func closesNext(rest string) bool {
	trimmed := strings.TrimLeft(rest, " \t\r\n")
	return trimmed != "" && (trimmed[0] == '}' || trimmed[0] == ']')
}
