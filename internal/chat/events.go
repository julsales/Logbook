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
	Token     string `json:"token"`
}

type DonePayload struct {
	ThreadID  int64 `json:"threadId"`
	MessageID int64 `json:"messageId"`
	NoteID    int64 `json:"noteId"`
}

type ErrorPayload struct {
	ThreadID int64  `json:"threadId"`
	NoteID   int64  `json:"noteId"`
	Message  string `json:"message"`
}
