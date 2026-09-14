package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"

	"logbook/internal/sourcedocs"
)

type sourceDocumentImporter interface {
	ImportApproved(context.Context, sourcedocs.ApprovedPDF) (sourcedocs.Document, error)
	Text(context.Context, int64) (string, error)
}

// sourceDocumentIndexer is implemented by sourcedocs.Service for RAG indexing.
type sourceDocumentIndexer interface {
	IndexForRAG(context.Context, int64) error
	Remove(int64) error
}

type pdfApproval struct {
	source sourcedocs.ApprovedPDF
	err    error
}

// SourceImports owns picker approval and the cancellable KB import workflow.
type SourceImports struct {
	ops             *Operations
	service         sourceDocumentImporter
	ensureWorkspace func() error
	pick            func(context.Context) (string, error)
	mu              sync.Mutex
	approved        map[string]pdfApproval
}

func NewSourceImports(ops *Operations, service sourceDocumentImporter, ensureWorkspace func() error, pick func(context.Context) (string, error)) *SourceImports {
	return &SourceImports{ops: ops, service: service, ensureWorkspace: ensureWorkspace, pick: pick, approved: make(map[string]pdfApproval)}
}

// Remember captures identity immediately after a native picker returns, not in the queued job.
func (s *SourceImports) Remember(path string) {
	if s == nil || !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return
	}
	key, err := filepath.Abs(path)
	if err != nil {
		return
	}
	source, err := sourcedocs.ApprovePDF(path)
	s.mu.Lock()
	s.approved[key] = pdfApproval{source: source, err: err}
	s.mu.Unlock()
}

func (s *SourceImports) approval(path string) (pdfApproval, error) {
	if s == nil || s.service == nil || s.ops == nil {
		return pdfApproval{}, errors.New("source document service is not ready")
	}
	key, err := filepath.Abs(path)
	if err != nil {
		return pdfApproval{}, err
	}
	s.mu.Lock()
	approved, ok := s.approved[key]
	s.mu.Unlock()
	if !ok {
		return pdfApproval{}, errors.New("path is not picker-approved")
	}
	return approved, approved.err
}

func (s *SourceImports) Start(ctx context.Context) (string, error) {
	if ctx == nil {
		return "", errors.New("app is not ready")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if s == nil || s.service == nil || s.ops == nil || s.pick == nil || s.ensureWorkspace == nil {
		return "", errors.New("source document service is not ready")
	}
	if err := s.ensureWorkspace(); err != nil {
		return "", err
	}
	path, err := s.pick(ctx)
	if err != nil || path == "" {
		return "", err
	}
	s.Remember(path)
	approved, err := s.approval(path)
	if err != nil {
		return "", err
	}
	return s.start(approved.source, nil)
}

type sourceImportResult struct {
	doc sourcedocs.Document
	err error
}

func (s *SourceImports) Import(path string) (sourcedocs.Document, error) {
	approved, err := s.approval(path)
	if err != nil {
		return sourcedocs.Document{}, err
	}
	done := make(chan sourceImportResult, 1)
	if _, err := s.start(approved.source, done); err != nil {
		return sourcedocs.Document{}, err
	}
	result := <-done
	return result.doc, result.err
}

func (s *SourceImports) start(source sourcedocs.ApprovedPDF, done chan<- sourceImportResult) (string, error) {
	return s.ops.Start("import", "kb-pdf", func(ctx context.Context, emit func(int, int, string)) (string, error) {
		doc, err := s.service.ImportApproved(ctx, source)
		if err != nil {
			if done != nil {
				done <- sourceImportResult{doc: doc, err: err}
			}
			return "", errors.New("source document import failed")
		}
		if indexer, ok := s.service.(sourceDocumentIndexer); ok {
			if indexErr := indexer.IndexForRAG(ctx, doc.ID); indexErr != nil {
				_ = indexer.Remove(doc.ID)
				if done != nil {
					done <- sourceImportResult{doc: doc, err: indexErr}
				}
				return "", errors.New("source document import failed")
			}
		}
		if done != nil {
			done <- sourceImportResult{doc: doc, err: nil}
		}
		emit(1, 1, "PDF reference")
		return "imported source document", nil
	})
}

func (s *SourceImports) Text(id int64) (string, error) {
	if s == nil || s.service == nil {
		return "", errors.New("source document service is not ready")
	}
	return s.service.Text(context.Background(), id)
}
