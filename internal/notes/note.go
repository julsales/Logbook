package notes

type Note struct {
	ID               int64
	Title            string
	BodyMarkdown     string
	Source           string
	SourcePath       string
	ContentHash      string
	FileStatus       FileStatus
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
	FileStatus FileStatus
}

type FileStatus string

const (
	FileOK         FileStatus = "ok"
	FileMissing    FileStatus = "missing"
	FileUnreadable FileStatus = "unreadable"
	FileUnsafe     FileStatus = "unsafe"
)

type SaveOutcome string

const (
	OutcomeSaved            SaveOutcome = "saved"
	OutcomeConflictResolved SaveOutcome = "conflict_resolved"
	OutcomeMissing          SaveOutcome = "missing"
)

type SaveResult struct {
	Note             Note
	Outcome          SaveOutcome
	RecoverySnapshot string
}

type ReconcileResult struct {
	Reconciled int
	Missing    int
}
