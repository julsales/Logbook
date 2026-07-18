package notes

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
	ID          int64
	Title       string
	Preview     string
	UpdatedAt   string
	Source      string
	SourcePath  string
	ContentHash string
	FileStatus  string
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
	OutcomeSaved            SaveOutcome = "saved"
	OutcomeConflictResolved SaveOutcome = "conflict_resolved"
	OutcomeMissing          SaveOutcome = "missing"
	OutcomeUnreadable       SaveOutcome = "unreadable"
	OutcomeUnsafe           SaveOutcome = "unsafe_path"
)

type SaveRequest struct {
	ID                  int64
	Title               string
	BodyMarkdown        string
	ExpectedContentHash string
}

type SaveResult struct {
	Note             Note
	Outcome          SaveOutcome
	RecoverySnapshot string
}

type RecoverySnapshot struct {
	ID           string
	NoteID       int64
	BodyMarkdown string
	CreatedAt    string
}

type ReconcileResult struct {
	Reconciled int
	Missing    int
}

func IsWritableStatus(status string) bool {
	return status == "" || status == string(FileOK)
}
