package app

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestOperationsEmitsOneTerminalEvent(t *testing.T) {
	var terminals atomic.Int32
	ops := NewOperations(func(event string, payload OperationEvent) {
		if payload.Terminal {
			terminals.Add(1)
		}
	})
	ops.SetWorkspace("ws-1")
	id, err := ops.Start("export", "markdown", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		emit(1, 1, "note.md")
		return "ok", nil
	})
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if id == "" {
		t.Fatal("empty job id")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && terminals.Load() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if terminals.Load() != 1 {
		t.Fatalf("terminal events = %d, want 1", terminals.Load())
	}
}

func TestOperationsCancel(t *testing.T) {
	var status OperationStatus
	done := make(chan struct{})
	ops := NewOperations(func(event string, payload OperationEvent) {
		if payload.Terminal {
			status = payload.Status
			close(done)
		}
	})
	ops.SetWorkspace("ws-1")
	id, err := ops.Start("import", "obsidian", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		<-ctx.Done()
		return "", ctx.Err()
	})
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	ops.Cancel(id)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for cancel")
	}
	if status != StatusCanceled {
		t.Fatalf("status = %q, want canceled", status)
	}
}

func TestOperationsRequiresWorkspace(t *testing.T) {
	ops := NewOperations(nil)
	if _, err := ops.Start("export", "txt", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		return "", errors.New("should not run")
	}); err == nil {
		t.Fatal("expected workspace required error")
	}
}

func TestCancelAllRejectsNewJobsWhileDraining(t *testing.T) {
	ops := NewOperations(nil)
	ops.SetWorkspace("ws-1")
	canceled := make(chan struct{})
	release := make(chan struct{})
	drained := make(chan struct{})
	_, err := ops.Start("ai", "", func(ctx context.Context, _ func(int, int, string)) (string, error) {
		<-ctx.Done()
		close(canceled)
		<-release
		return "", ctx.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() { ops.CancelAllAndWait(); close(drained) }()
	<-canceled
	_, err = ops.Start("ai", "", func(context.Context, func(int, int, string)) (string, error) { return "", nil })
	close(release)
	<-drained
	if err == nil {
		t.Fatal("new operation admitted while workspace is closing")
	}
	ops.SetWorkspace("ws-2")
	if _, err := ops.Start("ai", "", func(context.Context, func(int, int, string)) (string, error) { return "", nil }); err != nil {
		t.Fatal(err)
	}
	ops.CancelAllAndWait()
}

func TestCancelAllAndWaitUsesOneDeadlineForAllJobs(t *testing.T) {
	var terminals atomic.Int32
	ops := NewOperations(func(_ string, payload OperationEvent) {
		if payload.Terminal {
			terminals.Add(1)
		}
	})
	ops.waitTimeout = 50 * time.Millisecond
	ops.SetWorkspace("ws-1")
	release := make(chan struct{})
	started := make(chan struct{}, 2)
	for range 2 {
		if _, err := ops.Start("import", "markdown", func(context.Context, func(int, int, string)) (string, error) {
			started <- struct{}{}
			<-release
			return "done", nil
		}); err != nil {
			t.Fatalf("Start() error = %v", err)
		}
	}
	<-started
	<-started

	start := time.Now()
	ops.CancelAllAndWait()
	if elapsed := time.Since(start); elapsed > 90*time.Millisecond {
		t.Fatalf("CancelAllAndWait() elapsed = %v, want one shared deadline", elapsed)
	}
	close(release)
	deadline := time.Now().Add(time.Second)
	for terminals.Load() != 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if terminals.Load() != 2 {
		t.Fatalf("terminal events = %d, want 2", terminals.Load())
	}
}
