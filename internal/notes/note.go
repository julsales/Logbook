package notes

import (
	"crypto/sha256"
	"fmt"
)

type Note struct {
	ID               int64
	Title            string
	BodyMarkdown     string
	Source           string
	SourcePath       string
	ContentHash      string
	FileStatus       string
	LastReconciledAt string
	CreatedAt        string
	UpdatedAt        string
}

type Summary struct {
	ID         int64
	Title      string
	Preview    string
	UpdatedAt  string
	Source     string
	SourcePath string
	FileStatus string
}

type FileStatus string

const (
	FileOK         FileStatus = "ok"
	FileMissing    FileStatus = "missing"
	FileUnreadable FileStatus = "unreadable"
	FileUnsafe     FileStatus = "unsafe_path"
)

type SaveOutcome string

const (
	OutcomeSaved    SaveOutcome = "saved"
	OutcomeConflict SaveOutcome = "conflict"
	OutcomeMissing  SaveOutcome = "missing"
)

type SaveResult struct {
	Note    Note
	Outcome SaveOutcome
}

func HashContent(body string) string {
	h := sha256.Sum256([]byte(body))
	return fmt.Sprintf("%x", h)
}

type ReconcileResult struct {
	Reconciled int
	Missing    int
}
