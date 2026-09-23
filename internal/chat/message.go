package chat

// Message is a persisted chat row returned from Send.
type Message struct {
	ID        int64  `json:"id"`
	ThreadID  int64  `json:"threadId"`
	Role      string `json:"role"`
	Mode      string `json:"mode"`
	Body      string `json:"body"`
	CreatedAt string `json:"createdAt"`
}
