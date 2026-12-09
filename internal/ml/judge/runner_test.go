package judge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

const goodReply = `{"julgamentos":[{"letra":"A","correta":true,"motivo":"m"},{"letra":"B","correta":false,"motivo":"m"},{"letra":"C","correta":false,"motivo":"m"},{"letra":"D","correta":false,"motivo":"m"},{"letra":"E","correta":false,"motivo":"m"}],"consistente_gabarito":true,"mesmo_conteudo":true,"independente":true,"concorda_com_comando":true,"mantem_a_area":true,"qualidade":3,"motivo":"sem falhas"}`

// fakeClient records what the runner asks of Ollama.
type fakeClient struct {
	calls []string
	think []bool
	reply func(model, user string) (string, error)
	stuck string // a model that cannot be unloaded
}

func (f *fakeClient) CompleteJudge(_ context.Context, model, _, user string, _ json.RawMessage, think bool) (string, error) {
	f.calls = append(f.calls, "judge "+model)
	f.think = append(f.think, think)
	if f.reply == nil {
		return goodReply, nil
	}
	return f.reply(model, user)
}

func (f *fakeClient) UnloadModel(_ context.Context, model string) error {
	f.calls = append(f.calls, "unload "+model)
	if model == f.stuck {
		return fmt.Errorf("%s: %w", model, ai.ErrStillLoaded)
	}
	return nil
}

func TestRunnerNeverLoadsTheJudgeNextToAGeneratorThatStays(t *testing.T) {
	client := &fakeClient{stuck: "qwen3:8b"}
	_, err := (&Runner{Client: client}).Run(context.Background(), "llama3.2:3b", false, false, "qwen3:8b", items(2), nil)
	if !errors.Is(err, ErrNotFreed) {
		t.Fatalf("Run() error = %v, want ErrNotFreed", err)
	}
	if want := []string{"unload qwen3:8b"}; !slices.Equal(client.calls, want) {
		t.Fatalf("calls = %v, want the judge never asked", client.calls)
	}
}

func items(n int) []Item {
	base := enem.Question{ID: "b", Area: enem.AreaNatureza, Stem: "texto", Alternatives: []string{"a", "b", "c", "d", "e"}, AnswerKey: "A"}
	out := make([]Item, n)
	for i := range out {
		out[i] = Item{Base: base, Pair: derived.Pair{Question: "q?", Alternatives: []string{"a", "b", "c", "d", "e"}, Key: "A"}}
	}
	return out
}

func TestRunnerKeepsOneModelInMemoryAtATime(t *testing.T) {
	client := &fakeClient{}
	var progress []int
	verdicts, err := (&Runner{Client: client}).Run(context.Background(), "llama3.1:8b", false, false, "qwen3:8b", items(2), func(done, total int) {
		if total != 2 {
			t.Fatalf("total = %d, want 2", total)
		}
		progress = append(progress, done)
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"unload qwen3:8b", "judge llama3.1:8b", "judge llama3.1:8b", "unload llama3.1:8b"}
	if !slices.Equal(client.calls, want) {
		t.Fatalf("calls = %v, want %v", client.calls, want)
	}
	if len(verdicts) != 2 || verdicts[1] == nil || !verdicts[1].Passes {
		t.Fatalf("verdicts = %+v", verdicts)
	}
	if !slices.Equal(progress, []int{1, 2}) {
		t.Fatalf("progress = %v", progress)
	}
}

func TestRunnerLeavesNoVerdictForABadReplyOrAnUnreadablePair(t *testing.T) {
	calls := 0
	client := &fakeClient{reply: func(string, string) (string, error) {
		calls++
		if calls == 1 {
			return "não sei", nil
		}
		return goodReply, nil
	}}
	all := items(3)
	all[2].Pair.Alternatives = nil
	verdicts, err := (&Runner{Client: client}).Run(context.Background(), "llama3.1:8b", false, false, "qwen3:8b", all, nil)
	if err != nil {
		t.Fatal(err)
	}
	if verdicts[0] != nil || verdicts[1] == nil || verdicts[2] != nil {
		t.Fatalf("verdicts = %+v", verdicts)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want none for the pair without alternatives", calls)
	}
}

func TestRunnerStopsWhenTheJudgeDoesNotAnswer(t *testing.T) {
	client := &fakeClient{reply: func(string, string) (string, error) { return "", errors.New("model not found") }}
	_, err := (&Runner{Client: client}).Run(context.Background(), "llama3.1:8b", false, false, "qwen3:8b", items(6), nil)
	if !errors.Is(err, ErrNoAnswer) || !strings.Contains(err.Error(), "llama3.1:8b") {
		t.Fatalf("Run() error = %v, want ErrNoAnswer naming the judge", err)
	}
	if got := len(client.calls); got != 4 { // unload generator, two tries, unload judge
		t.Fatalf("calls = %v, want to give up after two failures", client.calls)
	}
}

func TestRunnerUnloadsTheJudgeWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	client := &fakeClient{}
	client.reply = func(string, string) (string, error) {
		cancel()
		return "", context.Canceled
	}
	_, err := (&Runner{Client: client}).Run(ctx, "llama3.1:8b", false, false, "qwen3:8b", items(3), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v", err)
	}
	if want := []string{"unload qwen3:8b", "judge llama3.1:8b", "unload llama3.1:8b"}; !slices.Equal(client.calls, want) {
		t.Fatalf("calls = %v, want %v", client.calls, want)
	}
}

func TestRunnerShowsTheJudgeAlternativesInTheTrainingStyle(t *testing.T) {
	var sent string
	client := &fakeClient{reply: func(_, user string) (string, error) {
		sent = user
		return goodReply, nil
	}}
	one := items(1)
	one[0].Pair.Alternatives = []string{"oxigênio", "nitrogênio;", "B) hidrogênio", "metano", "12"}
	if _, err := (&Runner{Client: client}).Run(context.Background(), "llama3.1:8b", false, false, "qwen3:8b", one, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sent, "A) Oxigênio.\nB) Nitrogênio.\nC) Hidrogênio.\nD) Metano.\nE) 12\nGabarito marcado pelo modelo: A\n") {
		t.Fatalf("user message = %q", sent)
	}
}

func TestRunnerAsksAReasoningJudgeToReasonAndStopsWhenItDoesNot(t *testing.T) {
	client := &fakeClient{}
	if _, err := (&Runner{Client: client}).Run(context.Background(), "qwen3:14b", true, false, "gemma3:4b", items(2), nil); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(client.think, []bool{true, true}) {
		t.Fatalf("think = %v", client.think)
	}
	client = &fakeClient{reply: func(string, string) (string, error) { return "", ai.ErrNoReasoning }}
	_, err := (&Runner{Client: client}).Run(context.Background(), "qwen3:14b", true, false, "gemma3:4b", items(5), nil)
	if !errors.Is(err, ai.ErrNoReasoning) || len(client.think) != 1 {
		t.Fatalf("Run() = %v after %d requests, want to stop at the first", err, len(client.think))
	}
}

func TestRunnerRunsBlindJudgeWithoutLeakingKeyAndTakesTurnsInMemory(t *testing.T) {
	var sentUser string
	const blindReply = `{"corretas":["A"],"melhor_letra":"A","confianca_unica":0.95,"mesmo_conteudo":1,"independente":1,"concorda_comando":1,"mantem_area":1,"copia_texto":0,"qualidade":3,"p_invalida":0.05}`
	client := &fakeClient{reply: func(_, user string) (string, error) {
		sentUser = user
		return blindReply, nil
	}}
	verdicts, err := (&Runner{Client: client}).Run(context.Background(), "gemma4:e4b", true, true, "qwen3:4b", items(2), nil)
	if err != nil {
		t.Fatal(err)
	}
	wantCalls := []string{"unload qwen3:4b", "judge gemma4:e4b", "judge gemma4:e4b", "unload gemma4:e4b"}
	if !slices.Equal(client.calls, wantCalls) {
		t.Fatalf("calls = %v, want %v", client.calls, wantCalls)
	}
	if !slices.Equal(client.think, []bool{true, true}) {
		t.Fatalf("think = %v, want [true true]", client.think)
	}
	if strings.Contains(sentUser, "Gabarito marcado pelo modelo") {
		t.Fatalf("blind document leaked derived key: %q", sentUser)
	}
	if len(verdicts) != 2 || verdicts[0] == nil || !verdicts[0].Passes {
		t.Fatalf("verdicts = %+v", verdicts)
	}
}
