package chat

const (
	EventToken       = "chat:token"
	EventDone        = "chat:done"
	EventError       = "chat:error"
	EventActionDone  = "chat:action:done"
	EventActionError = "chat:action:error"
)

type TokenPayload struct {
	ThreadID  int64  `json:"threadId"`
	MessageID int64  `json:"messageId"`
	NoteID    int64  `json:"noteId"`
	JobID     string `json:"jobId,omitempty"`
	Token     string `json:"token"`
}

type DonePayload struct {
	ThreadID  int64  `json:"threadId"`
	MessageID int64  `json:"messageId"`
	NoteID    int64  `json:"noteId"`
	JobID     string `json:"jobId,omitempty"`
}

type ErrorPayload struct {
	ThreadID int64  `json:"threadId"`
	NoteID   int64  `json:"noteId"`
	JobID    string `json:"jobId,omitempty"`
	Message  string `json:"message"`
}
