package main

import (
	"errors"
	"testing"
)

func TestFinishExportDoesNotEmitProgressOnFailure(t *testing.T) {
	emitted := false
	wantErr := errors.New("disk full")

	_, err := finishExport("note.txt", wantErr, func(int, int, string) {
		emitted = true
	})

	if !errors.Is(err, wantErr) {
		t.Fatalf("finishExport() error = %v, want %v", err, wantErr)
	}
	if emitted {
		t.Fatal("finishExport() emitted progress for a failed export")
	}
}

func TestFinishExportEmitsProgressOnSuccess(t *testing.T) {
	var label string

	message, err := finishExport("folder/note.txt", nil, func(_, _ int, got string) {
		label = got
	})

	if err != nil {
		t.Fatalf("finishExport() error = %v", err)
	}
	if label != "note.txt" {
		t.Fatalf("progress label = %q, want %q", label, "note.txt")
	}
	if message != "exported note.txt" {
		t.Fatalf("message = %q, want %q", message, "exported note.txt")
	}
}
