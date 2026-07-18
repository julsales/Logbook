package export

import (
	"regexp"
	"strings"
)

var (
	mdHeading   = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	mdBold      = regexp.MustCompile(`\*\*(.+?)\*\*|__(.+?)__`)
	mdItalic    = regexp.MustCompile(`\*(.+?)\*|_(.+?)_`)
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
	s = mdBold.ReplaceAllString(s, "$1$2")
	s = mdItalic.ReplaceAllString(s, "$1$2")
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
	back := escapeTSV(markdownToPlainText(body))
	return "Front\tBack\n" + front + "\t" + back + "\n"
}

func escapeTSV(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	value = strings.ReplaceAll(value, "\t", " ")
	value = strings.ReplaceAll(value, "\n", "<br>")
	return strings.TrimSpace(value)
}
