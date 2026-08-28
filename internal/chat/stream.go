package chat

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

func (s *Service) emitChatEvent(event string, payload any, modelID string, noteID int64) {
	if s.emit != nil {
		s.emit(event, payload)
	}
	if s.logger != nil {
		s.logger.Info("chat event", "event", event, "model", modelID, "note_id", noteID)
	}
}
