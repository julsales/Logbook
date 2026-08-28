package rag

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var headingPattern = regexp.MustCompile(`(?m)^#{1,6} .+$`)

// Chunk splits note text into stable chunks for indexing.
func Chunk(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	var blocks []string
	if headingPattern.MatchString(text) {
		for _, section := range splitHeadingBlocks(text) {
			blocks = append(blocks, splitParagraphs(section)...)
		}
	} else {
		blocks = splitParagraphs(text)
	}

	var chunks []string
	for _, block := range blocks {
		chunks = append(chunks, capBlock(block)...)
	}
	return chunks
}

func splitHeadingBlocks(text string) []string {
	indices := headingPattern.FindAllStringIndex(text, -1)
	if len(indices) == 0 {
		return []string{text}
	}

	var blocks []string
	if indices[0][0] > 0 {
		if prefix := strings.TrimSpace(text[:indices[0][0]]); prefix != "" {
			blocks = append(blocks, prefix)
		}
	}

	for i, loc := range indices {
		start := loc[0]
		end := len(text)
		if i+1 < len(indices) {
			end = indices[i+1][0]
		}
		if block := strings.TrimSpace(text[start:end]); block != "" {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

func splitParagraphs(text string) []string {
	parts := strings.Split(text, "\n\n")
	var paragraphs []string
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			paragraphs = append(paragraphs, trimmed)
		}
	}
	return paragraphs
}

func capBlock(text string) []string {
	if runeCount(text) <= MaxChunkRunes {
		return []string{text}
	}

	var chunks []string
	for _, paragraph := range splitParagraphs(text) {
		if runeCount(paragraph) <= MaxChunkRunes {
			chunks = append(chunks, paragraph)
			continue
		}
		chunks = append(chunks, splitRuneWindows(paragraph)...)
	}
	return chunks
}

func splitRuneWindows(text string) []string {
	var chunks []string
	for len(text) > 0 {
		if runeCount(text) <= MaxChunkRunes {
			chunks = append(chunks, text)
			break
		}
		cut := runeIndexAt(text, MaxChunkRunes)
		chunks = append(chunks, text[:cut])
		text = text[cut:]
	}
	return chunks
}

func runeCount(text string) int {
	return utf8.RuneCountInString(text)
}

func runeIndexAt(text string, runes int) int {
	if runes <= 0 {
		return 0
	}
	count := 0
	for i := range text {
		if count == runes {
			return i
		}
		count++
	}
	return len(text)
}
