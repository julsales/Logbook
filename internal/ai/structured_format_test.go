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
	if !strings.Contains(string(payload), `"think":false`) {
		t.Fatalf("payload = %s, want think:false on schema-constrained generation", payload)
	}
	plain, err := marshalChatCompletionRequest("gemma3:4b", Conversation{Document: "x"}, "system", false, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain), `"format"`) || strings.Contains(string(plain), `"think"`) {
		t.Fatalf("payload = %s, want no format or think without a schema", plain)
	}
}

func TestAConversationWithARepeatPenaltySendsItToOllama(t *testing.T) {
	payload, err := marshalChatCompletionRequest("gemma3:4b", Conversation{Document: "x", RepeatPenalty: 1.15}, "system", false, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"repeat_penalty":1.15`) {
		t.Fatalf("payload = %s, want repeat_penalty 1.15 in options", payload)
	}
	plain, err := marshalChatCompletionRequest("gemma3:4b", Conversation{Document: "x"}, "system", false, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain), `"repeat_penalty"`) {
		t.Fatalf("payload = %s, want no repeat_penalty when unset", plain)
	}
}
