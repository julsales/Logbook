package quizgen

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestCleanJSON(t *testing.T) {
	tests := []struct {
		name    string
		reply   string
		want    string
		wantErr error
	}{
		{name: "plain object", reply: `{"questions":[{"prompt":"p"}]}`, want: `{"questions":[{"prompt":"p"}]}`},
		{name: "code fence", reply: "```json\n{\"questions\":[]}\n```", want: `{"questions":[]}`},
		{name: "bare fence", reply: "```\n[{\"prompt\":\"p\"}]\n```", want: `[{"prompt":"p"}]`},
		{name: "prose around", reply: "Sure! Here is your quiz:\n{\"questions\":[]}\nHope it helps {really}.", want: `{"questions":[]}`},
		{name: "braces in prose before", reply: "Use the {format} below.\n{\"questions\":[]}", want: `{"questions":[]}`},
		{name: "reasoning block", reply: "<think>{\"draft\": true}</think>{\"questions\":[]}", want: `{"questions":[]}`},
		{name: "byte order mark", reply: "\ufeff{\"questions\":[]}", want: `{"questions":[]}`},
		{name: "trailing commas", reply: "{\"questions\":[{\"prompt\":\"a, b\",},],}", want: `{"questions":[{"prompt":"a, b"}]}`},
		{name: "escaped quote before a trailing comma", reply: `{"questions":[{"prompt":"say \"hi,]\"",},]}`, want: `{"questions":[{"prompt":"say \"hi,]\""}]}`},
		{name: "comma inside string kept", reply: `{"questions":[{"prompt":"x ,]"}]}`, want: `{"questions":[{"prompt":"x ,]"}]}`},
		{name: "smart quotes as delimiters", reply: "{“questions”:[{“prompt”:“p”}]}", want: `{"questions":[{"prompt":"p"}]}`},
		{name: "smart quotes inside valid strings kept", reply: `{"questions":[{"prompt":"the “cell” wall"}]}`, want: `{"questions":[{"prompt":"the “cell” wall"}]}`},
		{name: "mixed quotes are ambiguous", reply: "{\"questions\":[{“prompt”:\"p\"}]}", wantErr: ErrMalformedJSON},
		{name: "truncated", reply: `{"questions":[{"prompt":"p"`, wantErr: ErrMalformedJSON},
		{name: "no json", reply: "I cannot help with that.", wantErr: ErrNoJSON},
		{name: "empty", reply: "  ", wantErr: ErrNoJSON},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CleanJSON(tt.reply)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("CleanJSON() error = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("CleanJSON() error = %v", err)
			}
			if !jsonEqual(t, got, []byte(tt.want)) {
				t.Fatalf("CleanJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("result is not JSON: %v", err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("want is not JSON: %v", err)
	}
	xa, _ := json.Marshal(x)
	ya, _ := json.Marshal(y)
	return string(xa) == string(ya)
}
