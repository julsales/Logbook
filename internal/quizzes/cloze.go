package quizzes

import (
	"html"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var (
	headingPattern = regexp.MustCompile(`(?m)^#{1,6}\s+(.+)$`)
	bulletPattern  = regexp.MustCompile(`(?m)^\s*[-*+]\s+(.+)$`)
)

type generatedQuestion struct {
	Prompt string
	Answer string
	Area   string
}

// offlineFallbackFromNoteBody builds deterministic one-word practice questions
// from the note body when no typed model proposal is being confirmed. Fenced
// code is ignored. The accepted answer is never readable from the prompt under
// the same comparison used to score an attempt.
func offlineFallbackFromNoteBody(body string) []generatedQuestion {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	questions := make([]generatedQuestion, 0, 10)
	seen := make(map[string]bool)
	for _, line := range practiceLines(body) {
		question, ok := clozeLine(line)
		if !ok || seen[question.Prompt] {
			continue
		}
		seen[question.Prompt] = true
		questions = append(questions, question)
		if len(questions) == 10 {
			break
		}
	}
	return questions
}

func practiceLines(body string) []string {
	lines := make([]string, 0)
	var fenceChar byte
	fenceLength := 0
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) >= 3 && (trimmed[0] == '`' || trimmed[0] == '~') {
			run := 0
			for run < len(trimmed) && trimmed[run] == trimmed[0] {
				run++
			}
			if fenceLength == 0 && run >= 3 {
				fenceChar, fenceLength = trimmed[0], run
				continue
			}
			if fenceLength > 0 && trimmed[0] == fenceChar && run >= fenceLength && strings.TrimSpace(trimmed[run:]) == "" {
				fenceLength = 0
				continue
			}
		}
		if fenceLength > 0 || trimmed == "" || headingPattern.MatchString(trimmed) {
			continue
		}
		if match := bulletPattern.FindStringSubmatch(trimmed); match != nil {
			lines = append(lines, match[1])
			continue
		}
		lines = append(lines, trimmed)
	}
	return lines
}

func clozeLine(line string) (generatedQuestion, bool) {
	fields := strings.Fields(stripMarkup(line))
	if len(fields) < 3 {
		return generatedQuestion{}, false
	}
	// Bound full-line copies and scans even when every candidate leaks its answer.
	attempts := 0
	for i := len(fields) - 1; i >= 0 && attempts < 16; i-- {
		word := strings.Trim(fields[i], ".,;:!?\"'()[]")
		if len([]rune(word)) < 4 {
			continue
		}
		attempts++
		masked := append([]string(nil), fields...)
		masked[i] = "____"
		blankRune := len([]rune("Fill in the missing word: "))
		for _, field := range masked[:i] {
			blankRune += len([]rune(field)) + 1
		}
		prompt := truncateKeepingBlank("Fill in the missing word: "+strings.Join(masked, " "), 160, blankRune)
		if !strings.Contains(prompt, "____") || answerAppearsInPrompt(prompt, word) {
			continue
		}
		return generatedQuestion{Prompt: prompt, Answer: word}, true
	}
	return generatedQuestion{}, false
}

func stripMarkup(line string) string {
	// Plain prose needs no Markdown tree, including long repeated-word lines.
	if !strings.ContainsAny(line, "*_`[<\\&") {
		return line
	}
	source := []byte(line)
	document := goldmark.DefaultParser().Parse(text.NewReader(source))
	var visible strings.Builder
	_ = ast.Walk(document, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.Text:
			value := string(n.Segment.Value(source))
			if n.IsRaw() {
				visible.WriteString(value)
			} else {
				visible.WriteString(html.UnescapeString(string(util.UnescapePunctuations([]byte(value)))))
			}
			if n.SoftLineBreak() || n.HardLineBreak() {
				visible.WriteByte(' ')
			}
		case *ast.String:
			visible.Write(n.Value)
		case *ast.AutoLink:
			visible.Write(n.Label(source))
		}
		return ast.WalkContinue, nil
	})
	return visible.String()
}

func answerAppearsInPrompt(prompt, answer string) bool {
	promptNorm := normalizeAnswer(prompt)
	answerNorm := normalizeAnswer(stripMarkup(answer))
	if answerNorm == "" {
		return true
	}
	if strings.Contains(promptNorm, answerNorm) {
		return true
	}
	strippedPrompt := stripPunctuation(promptNorm)
	strippedAnswer := stripPunctuation(answerNorm)
	return strippedAnswer != "" && strings.Contains(strippedPrompt, strippedAnswer)
}

func stripPunctuation(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			return -1
		}
		return r
	}, value)
}

func truncateKeepingBlank(value string, max, blankRune int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	if blankRune < 0 || blankRune+len("____") > len(runes) || max < 5 {
		return truncateRunes(value, max)
	}
	end := blankRune + len([]rune("____"))
	if extra := len(runes) - end; extra > 0 {
		if extra > 12 {
			extra = 12
		}
		end += extra
	}
	if end > len(runes) {
		end = len(runes)
	}
	start := end - (max - 1)
	if start < 0 {
		start = 0
	}
	if start > blankRune {
		start = blankRune
	}
	snippet := string(runes[start:end])
	if start > 0 {
		return "…" + snippet
	}
	return snippet
}

func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return strings.TrimSpace(string(runes[:max-1])) + "…"
}

func normalizeAnswer(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
}

func answersMatch(expected, actual string) bool {
	return normalizeAnswer(expected) == normalizeAnswer(actual)
}
