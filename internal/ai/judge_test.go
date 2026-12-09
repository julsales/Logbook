package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// judgeServer records every /api/chat request and answers content.
func judgeServer(t *testing.T, content string, requests *[]map[string]any) *ChatClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			writeJSON(t, w, map[string]any{"models": []any{}})
		case "/api/chat":
			body, _ := io.ReadAll(r.Body)
			var request map[string]any
			if err := json.Unmarshal(body, &request); err != nil {
				t.Errorf("decode chat request: %v", err)
			}
			request["raw"] = string(body)
			*requests = append(*requests, request)
			writeJSON(t, w, map[string]any{"message": map[string]any{"content": content}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return &ChatClient{Host: strings.TrimPrefix(server.URL, "http://"), Used: &UsedModels{}}
}

func TestChatClient_CompleteJudge_sendsTheMessagesAsGivenWithoutSamplingOrThinking(t *testing.T) {
	var requests []map[string]any
	client := judgeServer(t, `{"ok":true}`, &requests)
	// The chat's language directive must not reach the judge, nor its window:
	// the judge reads one question and must stay small in memory.
	client.OutputLanguage = func() (string, error) { return "en", nil }
	client.ContextTokens = func(string) int { return 32768 }

	schema := json.RawMessage(`{"type":"object","properties":{"zeta":{},"alpha":{}}}`)
	got, err := client.CompleteJudge(context.Background(), "qwen3:14b", "system as given", "user as given", schema, false)
	if err != nil || got != `{"ok":true}` {
		t.Fatalf("CompleteJudge() = %q, %v", got, err)
	}
	request := requests[0]
	// The model writes the fields in schema order, so the order must survive.
	if raw := request["raw"].(string); !strings.Contains(raw, `"zeta":{},"alpha":{}`) {
		t.Fatalf("schema order lost: %s", raw)
	}
	options := request["options"].(map[string]any)
	if request["think"] != false || request["stream"] != false || options["temperature"] != float64(0) || options["num_predict"] != float64(8000) || options["num_ctx"] != float64(MinContextTokens) {
		t.Fatalf("request = %#v", request)
	}
	messages := request["messages"].([]any)
	if len(messages) != 2 || messages[0].(map[string]any)["content"] != "system as given" || messages[1].(map[string]any)["content"] != "user as given" {
		t.Fatalf("messages = %#v", messages)
	}
	if used := client.Used.List(); len(used) != 1 || used[0] != "qwen3:14b" {
		t.Fatalf("used = %v, want the judge recorded for unload on close", used)
	}
}

func TestChatClient_CompleteJudge_rejectsAnUnknownModelAndAnEmptyReply(t *testing.T) {
	var requests []map[string]any
	client := judgeServer(t, "  ", &requests)
	if _, err := client.CompleteJudge(context.Background(), "other:7b", "s", "u", nil, false); !errors.Is(err, ErrUnknownModel) {
		t.Fatalf("unknown model error = %v", err)
	}
	if _, err := client.CompleteJudge(context.Background(), "qwen3:14b", "s", "u", nil, false); err == nil {
		t.Fatal("empty reply accepted")
	}
}

// psServer lists a model as loaded until it was asked to unload and then
// polled lingering more times.
func psServer(t *testing.T, name string, lingering int, unloads *int) *ChatClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/ps":
			models := []any{}
			if *unloads == 0 || lingering > 0 {
				models = append(models, map[string]any{"name": name, "model": name})
			}
			if *unloads > 0 {
				lingering--
			}
			writeJSON(t, w, map[string]any{"models": models})
		case "/api/chat", "/api/embed":
			var request map[string]any
			_ = json.NewDecoder(r.Body).Decode(&request)
			if request["keep_alive"] != float64(0) {
				t.Errorf("unload request = %#v", request)
			}
			*unloads++
			writeJSON(t, w, map[string]any{"done": true})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return &ChatClient{Host: strings.TrimPrefix(server.URL, "http://")}
}

func TestChatClient_UnloadModel_returnsOnlyOnceTheModelIsGone(t *testing.T) {
	unloads := 0
	client := psServer(t, "llama3.1:8b", 2, &unloads)
	if err := client.UnloadModel(context.Background(), "llama3.1:8b"); err != nil {
		t.Fatalf("UnloadModel() error = %v", err)
	}
	if unloads != 1 {
		t.Fatalf("unload requests = %d, want 1", unloads)
	}
}

func TestChatClient_UnloadModel_failsWhenTheModelStays(t *testing.T) {
	unloads := 0
	client := psServer(t, "nomic-embed-text:latest", 1000, &unloads)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if err := client.UnloadModel(ctx, EmbedModel); !errors.Is(err, ErrStillLoaded) {
		t.Fatalf("UnloadModel() = %v while the model is still loaded", err)
	}
	// Ollama not answering is another failure: nothing is known to be loaded.
	gone := &ChatClient{Host: "127.0.0.1:1"}
	if err := gone.UnloadModel(context.Background(), EmbedModel); err == nil || errors.Is(err, ErrStillLoaded) {
		t.Fatalf("UnloadModel() without Ollama = %v", err)
	}
}

func TestChatClient_UnloadModel_leavesAModelThatIsNotLoadedAlone(t *testing.T) {
	unloads := 0
	client := psServer(t, "gemma3:4b", 0, &unloads)
	if err := client.UnloadModel(context.Background(), "llama3.1:8b"); err != nil || unloads != 0 {
		t.Fatalf("UnloadModel() = %v, %d requests; want nothing sent", err, unloads)
	}
}

// thinkingServer answers one chat request with the given message.
func thinkingServer(t *testing.T, message map[string]any, request *map[string]any) *ChatClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/chat" {
			_ = json.NewDecoder(r.Body).Decode(request)
			writeJSON(t, w, map[string]any{"message": message})
			return
		}
		writeJSON(t, w, map[string]any{"models": []any{}})
	}))
	t.Cleanup(server.Close)
	return &ChatClient{Host: strings.TrimPrefix(server.URL, "http://")}
}

func TestChatClient_CompleteJudge_reasonsWhenAskedAndReturnsOnlyTheAnswer(t *testing.T) {
	for name, message := range map[string]map[string]any{
		"separate field": {"thinking": "the key is {wrong}", "content": `{"ok":true}`},
		"inline block":   {"content": "<think>the key is {wrong}</think>\n" + `{"ok":true}`},
	} {
		var request map[string]any
		client := thinkingServer(t, message, &request)
		got, err := client.CompleteJudge(context.Background(), "qwen3:14b", "s", "u", nil, true)
		if err != nil || got != `{"ok":true}` {
			t.Fatalf("%s: CompleteJudge() = %q, %v", name, got, err)
		}
		options := request["options"].(map[string]any)
		// The reasoning and the answer need room beside the question.
		if request["think"] != true || options["temperature"] != float64(0) || options["num_ctx"] != float64(ReasoningJudgeContextTokens) {
			t.Fatalf("%s: request = %#v", name, request)
		}
	}
}

func TestChatClient_CompleteJudge_refusesAnAnswerWithoutTheReasoningItAskedFor(t *testing.T) {
	var request map[string]any
	client := thinkingServer(t, map[string]any{"content": `{"ok":true}`}, &request)
	if _, err := client.CompleteJudge(context.Background(), "qwen3:14b", "s", "u", nil, true); !errors.Is(err, ErrNoReasoning) {
		t.Fatalf("CompleteJudge() error = %v, want ErrNoReasoning", err)
	}
}
