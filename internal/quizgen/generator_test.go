package quizgen

import (
	"context"
	"errors"
	"strings"
	"testing"

	"logbook/internal/quizzes"
)

type fakeCompleter struct {
	replies map[string]string
	errs    map[string]error
	calls   []fakeCall
}

type fakeCall struct {
	instructions, document string
	schema                 map[string]any
}

// kindOf tells the two calls apart by the schema each one sends.
func kindOf(schema map[string]any) string {
	item := schema["properties"].(map[string]any)["questions"].(map[string]any)["items"].(map[string]any)
	if _, ok := item["properties"].(map[string]any)["alternatives"]; ok {
		return "mc"
	}
	return "typed"
}

func (f *fakeCompleter) CompleteStructured(_ context.Context, _ string, instructions, document string, schema map[string]any) (string, error) {
	f.calls = append(f.calls, fakeCall{instructions, document, schema})
	kind := kindOf(schema)
	if err := f.errs[kind]; err != nil {
		return "", err
	}
	return f.replies[kind], nil
}

const mcReply = "```json\n{\"questions\":[{\"bloom\":\"recall\",\"prompt\":\"Which organelle makes ATP?\",\"alternatives\":[{\"text\":\"Mitochondria\",\"correct\":true},{\"text\":\"Nucleus\",\"correct\":false},{\"text\":\"Ribosome\",\"correct\":false},{\"text\":\"Golgi\",\"correct\":false}],\"explanation\":\"From the note.\"},{\"prompt\":\"Broken\",\"alternatives\":[]}]}\n```"
const typedReply = `{"questions":[{"bloom":"understanding","prompt":"What molecule carries energy in the cell?","answer":"ATP"}]}`

func TestGeneratorMakesOneCallPerTypeWithItsSchemaAndCombines(t *testing.T) {
	client := &fakeCompleter{replies: map[string]string{"mc": mcReply, "typed": typedReply}}
	generator := Generator{Client: client, Shuffle: func(int, func(i, j int)) {}}
	got, err := generator.Generate(context.Background(), "gemma3:4b", "Mitochondria make ATP.", Counts{MultipleChoice: 4, Typed: 2})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if len(client.calls) != 2 || kindOf(client.calls[0].schema) != "mc" || kindOf(client.calls[1].schema) != "typed" {
		t.Fatalf("calls = %+v, want one multiple-choice call then one typed call", client.calls)
	}
	for _, call := range client.calls {
		if call.document != "Mitochondria make ATP." {
			t.Fatalf("document = %q, want the note", call.document)
		}
		for _, rule := range []string{"recall", "understanding", "application", "only from the note", "exactly one"} {
			if !strings.Contains(strings.ToLower(call.instructions), rule) {
				t.Fatalf("instructions miss %q:\n%s", rule, call.instructions)
			}
		}
	}
	if !strings.Contains(client.calls[0].instructions, "misconception") {
		t.Fatal("multiple-choice instructions do not ask for misconception distractors")
	}
	if !strings.Contains(client.calls[0].instructions, "4 ") || !strings.Contains(client.calls[1].instructions, "2 ") {
		t.Fatal("instructions do not ask for the requested number of questions")
	}
	if len(got.Items) != 2 || got.Items[0].Type != quizzes.ItemMultipleChoice || got.Items[1].Type != quizzes.ItemTyped || got.Rejected != 1 {
		t.Fatalf("result = %+v", got)
	}
}

func TestGeneratorShufflesAlternatives(t *testing.T) {
	client := &fakeCompleter{replies: map[string]string{"mc": mcReply}}
	reverse := func(n int, swap func(i, j int)) {
		for i := 0; i < n/2; i++ {
			swap(i, n-1-i)
		}
	}
	got, err := Generator{Client: client, Shuffle: reverse}.Generate(context.Background(), "gemma3:4b", "note", Counts{MultipleChoice: 3})
	if err != nil {
		t.Fatal(err)
	}
	alternatives := got.Items[0].Alternatives
	if alternatives[3].Text != "Mitochondria" || !alternatives[3].Correct || alternatives[0].Correct {
		t.Fatalf("alternatives = %+v, want the correct one moved with its flag", alternatives)
	}
	if len(client.calls) != 1 {
		t.Fatalf("calls = %d, want only the multiple-choice call when no typed question is asked", len(client.calls))
	}
}

func TestGeneratorKeepsOneTypeWhenTheOtherFails(t *testing.T) {
	client := &fakeCompleter{replies: map[string]string{"typed": typedReply}, errs: map[string]error{"mc": errors.New("model error")}}
	got, err := Generator{Client: client}.Generate(context.Background(), "gemma3:4b", "note", Counts{MultipleChoice: 3, Typed: 3})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if len(got.Items) != 1 || got.FailedCalls != 1 {
		t.Fatalf("result = %+v", got)
	}
}

func TestGeneratorFailsClearlyWhenNothingIsValid(t *testing.T) {
	client := &fakeCompleter{replies: map[string]string{"mc": "Sorry, I can't.", "typed": `{"questions":[{"prompt":"","answer":""}]}`}}
	_, err := Generator{Client: client}.Generate(context.Background(), "gemma3:4b", "note", Counts{MultipleChoice: 3, Typed: 3})
	if !errors.Is(err, ErrNoValidItems) {
		t.Fatalf("Generate() error = %v, want ErrNoValidItems", err)
	}
}

func TestGeneratorStopsWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := &fakeCompleter{errs: map[string]error{"mc": context.Canceled}}
	_, err := Generator{Client: client}.Generate(ctx, "gemma3:4b", "note", Counts{MultipleChoice: 3, Typed: 3})
	if !errors.Is(err, context.Canceled) || len(client.calls) > 1 {
		t.Fatalf("Generate() error = %v after %d calls, want canceled", err, len(client.calls))
	}
}
