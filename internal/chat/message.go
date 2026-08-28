package chat

// Message is a persisted chat row returned from Send.
type Message struct {
	ID        int64
	ThreadID  int64
	Role      string
	Mode      string
	Body      string
	CreatedAt string
}
