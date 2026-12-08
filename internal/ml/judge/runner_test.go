package judge

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

const goodReply = `{"julgamentos":[{"letra":"A","correta":true,"motivo":"m"},{"letra":"B","correta":false,"motivo":"m"},{"letra":"C","correta":false,"motivo":"m"},{"letra":"D","correta":false,"motivo":"m"},{"letra":"E","correta":false,"motivo":"m"}],"consistente_gabarito":true,"mesmo_conteudo":true,"independente":true,"concorda_com_comando":true,"mantem_a_area":true,"qualidade":3,"motivo":"sem falhas"}`

// fakeClient records what the runner asks of Ollama.
type fakeClient struct {
	calls []string
	reply func(model, user string) (string, error)
}

func (f *fakeClient) CompleteJudge(_ context.Context, model, _, user string, _ map[string]any) (string, error) {
	f.calls = append(f.calls, "judge "+model)
	if f.reply == nil {
		return goodReply, nil
	}
	return f.reply(model, user)
}

func (f *fakeClient) UnloadModel(_ context.Context, model string) error {
	f.calls = append(f.calls, "unload "+model)
	return nil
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
	runner := &Runner{Client: client}
	var progress []int
	opinions, err := runner.Run(context.Background(), []string{"llama3.1:8b", "gemma3:4b"}, "qwen3:8b", items(2), func(done, total int) {
		if total != 4 {
			t.Fatalf("total = %d, want 4", total)
		}
		progress = append(progress, done)
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"unload qwen3:8b", "judge llama3.1:8b", "judge llama3.1:8b",
		"unload llama3.1:8b", "judge gemma3:4b", "judge gemma3:4b",
		"unload gemma3:4b",
	}
	if !slices.Equal(client.calls, want) {
		t.Fatalf("calls = %v, want %v", client.calls, want)
	}
	if len(opinions) != 2 || len(opinions[1]) != 2 || opinions[1][1].Judge != "gemma3:4b" || opinions[1][1].Verdict == nil || !opinions[1][1].Verdict.Passes {
		t.Fatalf("opinions = %+v", opinions)
	}
	if !slices.Equal(progress, []int{1, 2, 3, 4}) {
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
	opinions, err := (&Runner{Client: client}).Run(context.Background(), []string{"llama3.1:8b"}, "qwen3:8b", all, nil)
	if err != nil {
		t.Fatal(err)
	}
	if opinions[0][0].Verdict != nil || opinions[1][0].Verdict == nil || opinions[2][0].Verdict != nil {
		t.Fatalf("opinions = %+v", opinions)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want none for the pair without alternatives", calls)
	}
}

func TestRunnerStopsWhenTheJudgeDoesNotAnswer(t *testing.T) {
	client := &fakeClient{reply: func(string, string) (string, error) { return "", errors.New("model not found") }}
	_, err := (&Runner{Client: client}).Run(context.Background(), []string{"llama3.1:8b"}, "qwen3:8b", items(6), nil)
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
	_, err := (&Runner{Client: client}).Run(ctx, []string{"llama3.1:8b"}, "qwen3:8b", items(3), nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() error = %v", err)
	}
	if want := []string{"unload qwen3:8b", "judge llama3.1:8b", "unload llama3.1:8b"}; !slices.Equal(client.calls, want) {
		t.Fatalf("calls = %v, want %v", client.calls, want)
	}
}
