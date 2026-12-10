package ai

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAConversationWithAFormatConstrainsTheReply(t *testing.T) {
	schema := json.RawMessage(`{"type":"array"}`)
	payload, err := marshalChatCompletionRequest("gemma3:4b", Conversation{Document: "x", Format: schema}, "system", false, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"format":{"type":"array"}`) {
		t.Fatalf("payload = %s, want the schema as format", payload)
	}
	plain, err := marshalChatCompletionRequest("gemma3:4b", Conversation{Document: "x"}, "system", false, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain), `"format"`) {
		t.Fatalf("payload = %s, want no format without a schema", plain)
	}
}
