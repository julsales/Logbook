package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type OperationStatus string

const (
	StatusRunning  OperationStatus = "running"
	StatusSuccess  OperationStatus = "success"
	StatusCanceled OperationStatus = "canceled"
	StatusError    OperationStatus = "error"
)

type OperationEvent struct {
	JobID        string
	WorkspaceID  string
	Operation    string
	Format       string
	Current      int
	Total        int
	DisplayLabel string
	Status       OperationStatus
	Message      string
	Terminal     bool
}

type EventSink func(event string, payload OperationEvent)

type Operations struct {
	mu          sync.Mutex
	jobs        map[string]*job
	sink        EventSink
	wsID        string
	waitTimeout time.Duration
}

type job struct {
	id     string
	wsID   string
	cancel context.CancelFunc
	done   chan struct{}
	ended  bool
}

func NewOperations(sink EventSink) *Operations {
	return &Operations{jobs: map[string]*job{}, sink: sink, waitTimeout: 10 * time.Second}
}

func (o *Operations) SetWorkspace(workspaceID string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.wsID = workspaceID
}

func (o *Operations) Start(operation string, format string, run func(ctx context.Context, emit func(current, total int, label string)) (string, error)) (string, error) {
	o.mu.Lock()
	wsID := o.wsID
	if wsID == "" {
		o.mu.Unlock()
		return "", fmt.Errorf("workspace is not open")
	}
	ctx, cancel := context.WithCancel(context.Background())
	id := uuid.NewString()
	j := &job{id: id, wsID: wsID, cancel: cancel, done: make(chan struct{})}
	o.jobs[id] = j
	o.mu.Unlock()

	emitProgress := func(current, total int, label string) {
		o.emit(OperationEvent{
			JobID: id, WorkspaceID: wsID, Operation: operation, Format: format,
			Current: current, Total: total, DisplayLabel: label, Status: StatusRunning,
		}, false)
	}
	go func() {
		defer cancel()
		defer close(j.done)
		msg, err := run(ctx, emitProgress)
		status := StatusSuccess
		if ctx.Err() != nil {
			status = StatusCanceled
			if msg == "" {
				msg = "canceled"
			}
		} else if err != nil {
			status = StatusError
			msg = err.Error()
		}
		o.finish(j, operation, format, status, msg)
	}()
	return id, nil
}

func (o *Operations) Cancel(jobID string) {
	o.mu.Lock()
	j := o.jobs[jobID]
	o.mu.Unlock()
	if j != nil {
		j.cancel()
	}
}

func (o *Operations) CancelAllAndWait() {
	o.mu.Lock()
	// Stop admission before taking the snapshot so closing cannot miss a new job.
	o.wsID = ""
	jobs := make([]*job, 0, len(o.jobs))
	for _, j := range o.jobs {
		jobs = append(jobs, j)
		j.cancel()
	}
	o.mu.Unlock()
	timer := time.NewTimer(o.waitTimeout)
	defer timer.Stop()
	for _, j := range jobs {
		select {
		case <-j.done:
		case <-timer.C:
			return
		}
	}
}

func (o *Operations) finish(j *job, operation, format string, status OperationStatus, message string) {
	o.mu.Lock()
	if j.ended {
		o.mu.Unlock()
		return
	}
	j.ended = true
	delete(o.jobs, j.id)
	o.mu.Unlock()
	o.emit(OperationEvent{
		JobID: j.id, WorkspaceID: j.wsID, Operation: operation, Format: format,
		Status: status, Message: message, Terminal: true,
	}, true)
}

func (o *Operations) emit(event OperationEvent, terminal bool) {
	if o.sink == nil {
		return
	}
	name := "operation:progress"
	if terminal {
		name = "operation:done"
	}
	o.sink(name, event)
}
