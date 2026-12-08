package quizgen

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type judgeCompleter struct {
	reply    string
	err      error
	model    string
	document string
}

func (c *judgeCompleter) CompleteStructured(_ context.Context, modelID, _, document string, schema map[string]any) (string, error) {
	c.model, c.document = modelID, document
	if len(schema) == 0 {
		return "", errors.New("no schema")
	}
	return c.reply, c.err
}

func TestJudge_readsTheVerdictOfTheSelectedModel(t *testing.T) {
	cases := []struct {
		name, reply string
		err         error
		want        bool
		wantErr     bool
	}{
		{name: "accepted", reply: `{"correct": true}`, want: true},
		{name: "refused", reply: `{"correct": false}`},
		{name: "fenced with reasoning", reply: "<think>hmm</think>\n```json\n{\"correct\": true}\n```", want: true},
		{name: "no verdict", reply: `{"answer": "yes"}`, wantErr: true},
		{name: "verdict is not a boolean", reply: `{"correct": "yes"}`, wantErr: true},
		{name: "prose", reply: "Yes, it is correct.", wantErr: true},
		{name: "model unreachable", err: errors.New("connection refused"), wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			completer := &judgeCompleter{reply: tc.reply, err: tc.err}
			judge := Judge{Client: completer, Model: func() (string, error) { return "qwen3:4b", nil }}
			got, err := judge.Equivalent(context.Background(), "O que a célula produz?", "energia", "ATP")
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Equivalent() = %v, want %v", got, tc.want)
			}
			if completer.model != "qwen3:4b" {
				t.Errorf("model = %q", completer.model)
			}
			for _, part := range []string{"O que a célula produz?", "energia", "ATP"} {
				if !strings.Contains(completer.document, part) {
					t.Errorf("document lacks %q: %s", part, completer.document)
				}
			}
		})
	}
}

func TestJudge_failsWithoutAModel(t *testing.T) {
	completer := &judgeCompleter{reply: `{"correct": true}`}
	judge := Judge{Client: completer, Model: func() (string, error) { return "", errors.New("no workspace") }}
	if ok, err := judge.Equivalent(context.Background(), "q", "a", "b"); ok || err == nil {
		t.Fatalf("Equivalent() = %v, %v", ok, err)
	}
	if completer.model != "" {
		t.Errorf("the model was called")
	}
}
