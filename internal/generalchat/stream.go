package generalchat

import "strings"

func chunkReply(reply string) []string {
	if reply == "" {
		return nil
	}
	words := strings.Fields(reply)
	if len(words) <= 1 {
		return []string{reply}
	}
	var chunks []string
	for i, word := range words {
		if i < len(words)-1 {
			chunks = append(chunks, word+" ")
		} else {
			chunks = append(chunks, word)
		}
	}
	return chunks
}
