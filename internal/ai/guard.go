package ai

import (
	"regexp"
	"strings"
)

var (
	noteTextReplacer = strings.NewReplacer(
		DocumentBegin, "BEGIN\\u005fNOTE\\u005fDOCUMENT",
		DocumentEnd, "END\\u005fNOTE\\u005fDOCUMENT",
		"<|", "<\\u007c",
		"|>", "\\u007c>",
		"<start_of_turn>", "<start\\u005fof\\u005fturn>",
		"<end_of_turn>", "<end\\u005fof\\u005fturn>",
		"[INST]", "[\\u0049NST]",
		"[/INST]", "[/\\u0049NST]",
		"<<SYS>>", "<<\\u0053YS>>",
		"<</SYS>>", "<</\\u0053YS>>",
	)
	guardMarkerPattern = regexp.MustCompile(`(?i)(BEGIN|END)(_|\\u005f)NOTE(_|\\u005f)DOCUMENT`)
	// Commentary about trust or instructions only counts as guard chatter when it
	// also refers to the note/document; otherwise it is ordinary topical content.
	guardSubjectPattern    = regexp.MustCompile(`(?i)\b(note|document|nota|documento)\b`)
	guardCommentaryPattern = regexp.MustCompile(`(?i)\buntrusted\b|n[ãa]o confi[áa]vel|reference material only|(ignor|disregard|desconsider)[^.\n]{0,80}instru[cç]|instru[cç][^.\n]{0,80}(ignor|disregard|desconsider)`)
)

func escapeDocumentDelimiters(document string) string {
	return noteTextReplacer.Replace(document)
}

func stripGuardCommentary(reply string) string {
	lines := strings.Split(reply, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if !guardMarkerPattern.MatchString(line) {
			kept = append(kept, line)
		}
	}
	paragraphs := strings.Split(strings.Join(kept, "\n"), "\n\n")
	for len(paragraphs) > 0 && isGuardCommentary(paragraphs[0]) {
		paragraphs = paragraphs[1:]
	}
	for len(paragraphs) > 0 && isGuardCommentary(paragraphs[len(paragraphs)-1]) {
		paragraphs = paragraphs[:len(paragraphs)-1]
	}
	return strings.TrimSpace(strings.Join(paragraphs, "\n\n"))
}

func isGuardCommentary(paragraph string) bool {
	return guardCommentaryPattern.MatchString(paragraph) && guardSubjectPattern.MatchString(paragraph)
}
