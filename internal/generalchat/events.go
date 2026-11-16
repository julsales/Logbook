package generalchat

const (
	EventToken = "generalchat:token"
	EventDone  = "generalchat:done"
	EventError = "generalchat:error"
)

type TokenPayload struct {
	ThreadID  int64  `json:"threadId"`
	MessageID int64  `json:"messageId"`
	JobID     string `json:"jobId,omitempty"`
	Token     string `json:"token"`
}

type DonePayload struct {
	ThreadID  int64  `json:"threadId"`
	MessageID int64  `json:"messageId"`
	JobID     string `json:"jobId,omitempty"`
}

type ErrorPayload struct {
	ThreadID int64  `json:"threadId"`
	JobID    string `json:"jobId"`
	Message  string `json:"message"`
}
