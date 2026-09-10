package chat

const (
	EventToken = "chat:token"
	EventDone  = "chat:done"
	EventError = "chat:error"
)

type TokenPayload struct {
	ThreadID  int64  `json:"threadId"`
	MessageID int64  `json:"messageId"`
	Token     string `json:"token"`
}

type DonePayload struct {
	ThreadID  int64 `json:"threadId"`
	MessageID int64 `json:"messageId"`
}

type ErrorPayload struct {
	ThreadID int64  `json:"threadId"`
	Message  string `json:"message"`
}
