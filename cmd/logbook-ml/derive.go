package main

import (
	"logbook/internal/ai"
	"logbook/internal/chat"
	"logbook/internal/ml/derived"
)

var (
	defaultBasePath     = mlData("base-questions.jsonl")
	defaultDerivedPath  = mlData("derived.jsonl")
	defaultLabelledPath = mlData("labelled.jsonl")
)

var newCompleter = func() derived.Completer {
	return chat.ChatClientAdapter{Client: &ai.ChatClient{}}
}

func mark(ok bool) string {
	if ok {
		return "✓"
	}
	return "✗"
}
