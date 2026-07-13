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
	FileOK        FileStatus = "ok"
	FileMissing   FileStatus = "missing"
	FileUnreadable FileStatus = "unreadable"
	FileUnsafe    FileStatus = "unsafe_path"
	FileConflict  FileStatus = "conflict"
)

type SaveResult struct {
	Note       Note
	Outcome    string
	SnapshotPath string
}

const (
	SaveOutcomeSaved    = "saved"
	SaveOutcomeConflict = "conflict"
	SaveOutcomeMissing  = "missing"
)

type ReconcileResult struct {
	Reconciled int
	Missing    int
}

func HashContent(body string) string {
	h := sha256.Sum256([]byte(body))
	return fmt.Sprintf("%x", h)
}