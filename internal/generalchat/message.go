package generalchat

type Citation struct {
	SourceKind string `json:"sourceKind"`
	SourceID   int64  `json:"sourceId"`
	ChunkID    int64  `json:"chunkId"`
	Title      string `json:"title"`
}

type Message struct {
	ID        int64      `json:"id"`
	ThreadID  int64      `json:"threadId"`
	Role      string     `json:"role"`
	Mode      string     `json:"mode"`
	Body      string     `json:"body"`
	CreatedAt string     `json:"createdAt"`
	Citations []Citation `json:"citations,omitempty"`
}

// Conversation is one general-chat thread in the conversation list.
type Conversation struct {
	ID int64 `json:"id"`
	// Title is the name the person gave the conversation, else the start of
	// its first user message, empty before one is sent.
	Title        string `json:"title"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
	MessageCount int    `json:"messageCount"`
	Current      bool   `json:"current"`
	// Snippet is the message text a search matched, empty outside a search
	// and when the title matched.
	Snippet string `json:"snippet"`
}
