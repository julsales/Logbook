package chat

func chunkReply(reply string) []string {
	if reply == "" {
		return nil
	}
	// Keep original separators so concatenating tokens reproduces the reply
	// (Markdown newlines, indentation, and repeated spaces must survive).
	var chunks []string
	i := 0
	n := len(reply)
	for i < n {
		j := i
		for j < n && !isASCIISpace(reply[j]) {
			j++
		}
		k := j
		for k < n && isASCIISpace(reply[k]) {
			k++
		}
		chunks = append(chunks, reply[i:k])
		i = k
	}
	return chunks
}

func isASCIISpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	default:
		return false
	}
}

func (s *Service) emitChatEvent(event string, payload any, modelID string, noteID int64) {
	if s.emit != nil {
		s.emit(event, payload)
	}
	if s.logger != nil {
		s.logger.Info("chat event", "event", event, "model", modelID, "note_id", noteID)
	}
}
