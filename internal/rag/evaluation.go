package rag

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"logbook/internal/ai"
)

// EvaluationCorpus returns the indexed embedding corpus for annotation and
// fingerprinting. It performs no model calls and never logs source text.
func (s *Service) EvaluationCorpus() ([]Hit, error) {
	current, err := s.currentWorkspace()
	if err != nil {
		return nil, err
	}
	repo := newRepository(current.DB())
	chunks, err := repo.listEmbeddedChunks(ai.EmbedModel)
	if err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(chunks))
	seen := map[string]bool{}
	for _, c := range chunks {
		sourcePath, err := repo.sourcePath(c.SourceKind, c.SourceID)
		if err != nil {
			return nil, err
		}
		title := repo.sourceTitle(c.SourceKind, c.SourceID)
		// A source's managed relative file path survives equivalent database/index
		// reconstruction. The occurrence index distinguishes repeated paragraphs.
		// Content/title changes invalidate annotations; raw paths stay out of reports.
		raw, _ := json.Marshal(struct {
			Version, Kind, Path, Title, Text string
			Index                            int
		}{"chunk-v2", c.SourceKind, path.Clean(strings.ReplaceAll(sourcePath, `\`, "/")), title, c.Text, c.Index})
		hash := sha256.Sum256(raw)
		key := hex.EncodeToString(hash[:])
		if seen[key] {
			return nil, fmt.Errorf("ambiguous evaluation source identities")
		}
		seen[key] = true
		hits = append(hits, Hit{EvaluationKey: key, ChunkID: c.ChunkID, SourceKind: c.SourceKind, SourceID: c.SourceID, Title: title, Text: c.Text})
	}
	return hits, nil
}

func (r *repository) sourcePath(kind string, id int64) (string, error) {
	var query string
	switch kind {
	case SourceKindNote:
		query = `SELECT source_path FROM notes WHERE id=?`
	case SourceKindKB:
		query = `SELECT rel_path FROM ai_source_documents WHERE id=?`
	default:
		return "", fmt.Errorf("unsupported evaluation source kind")
	}
	var sourcePath string
	if err := r.db.QueryRow(query, id).Scan(&sourcePath); err != nil || strings.TrimSpace(sourcePath) == "" {
		return "", fmt.Errorf("evaluation source requires a persistent relative path")
	}
	return sourcePath, nil
}
