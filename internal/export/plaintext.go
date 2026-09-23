package export

import (
	"regexp"
	"strings"
)

var (
	mdHeading   = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	mdBold      = regexp.MustCompile(`\*\*(.+?)\*\*`)
	mdBoldUnder = regexp.MustCompile(`__([^_\n]*\s[^_\n]*)__`)
	mdItalic    = regexp.MustCompile(`\*(.+?)\*`)
	mdItalUnder = regexp.MustCompile(`_([^_\n]*\s[^_\n]*)_`)
	mdCodeFence = regexp.MustCompile("(?s)```[a-zA-Z0-9_-]*\\n(.*?)```")
	mdInline    = regexp.MustCompile("`([^`]+)`")
	mdLink      = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	mdImage     = regexp.MustCompile(`!\[([^\]]*)\]\([^)]+\)`)
	mdList      = regexp.MustCompile(`(?m)^\s*[-*+]\s+`)
	mdOrdered   = regexp.MustCompile(`(?m)^\s*\d+\.\s+`)
)

func markdownToPlainText(input string) string {
	s := strings.ReplaceAll(input, "\r\n", "\n")
	s = mdCodeFence.ReplaceAllString(s, "$1")
	s = mdImage.ReplaceAllString(s, "$1")
	s = mdLink.ReplaceAllString(s, "$1")
	s = mdHeading.ReplaceAllString(s, "")
	s = mdBold.ReplaceAllString(s, "$1")
	s = mdBoldUnder.ReplaceAllString(s, "$1")
	s = mdItalic.ReplaceAllString(s, "$1")
	s = mdItalUnder.ReplaceAllString(s, "$1")
	s = mdInline.ReplaceAllString(s, "$1")
	s = mdList.ReplaceAllString(s, "• ")
	s = mdOrdered.ReplaceAllString(s, "• ")
	// collapse 3+ newlines to 2
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(s) + "\n"
}

func ankiTSV(title string, body string) string {
	front := escapeTSV(title)
	if front == "" {
		front = "Note"
	}
	back := escapeTSV(strings.TrimSpace(markdownToPlainText(body)))
	return "Front\tBack\n" + front + "\t" + back + "\n"
}

type ankiCard struct {
	Front string
	Back  string
}

func ankiTSVFromCards(cards []ankiCard, fallbackTitle, fallbackBody string) string {
	if len(cards) == 0 {
		return ankiTSV(fallbackTitle, fallbackBody)
	}
	var b strings.Builder
	b.WriteString("Front\tBack\n")
	wrote := 0
	for _, card := range cards {
		front := escapeTSV(card.Front)
		back := escapeTSV(card.Back)
		if front == "" || back == "" {
			continue
		}
		b.WriteString(front)
		b.WriteString("\t")
		b.WriteString(back)
		b.WriteString("\n")
		wrote++
	}
	if wrote == 0 {
		return ankiTSV(fallbackTitle, fallbackBody)
	}
	return b.String()
}

func escapeTSV(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	value = strings.ReplaceAll(value, "\t", " ")
	value = strings.ReplaceAll(value, "\n", "<br>")
	return strings.TrimSpace(value)
}
