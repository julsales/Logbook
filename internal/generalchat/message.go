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
