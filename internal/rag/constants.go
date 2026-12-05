package rag

const (
	SourceKindNote = "note"
	SourceKindKB   = "kb"
	MaxChunkRunes  = 800
)

// IndexModelKey is the rag_embeddings.model_id of the current note index:
// ai.EmbedModel vectors of chunks embedded with documentPrefix. Ollama is
// still called with ai.EmbedModel. Vectors stored under an older key (the
// bare model id, before the prefixes) count as missing, so the background
// sync re-embeds existing workspaces, and the upsert replaces their row.
const IndexModelKey = "nomic-embed-text#search-v1"

// nomic-embed-text task prefixes: documents and queries are embedded with
// different instructions, which separates related from unrelated text.
const (
	documentPrefix = "search_document: "
	queryPrefix    = "search_query: "
)
