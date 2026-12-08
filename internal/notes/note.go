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
	ID          int64
	Title       string
	Preview     string
	UpdatedAt   string
	Source      string
	SourcePath  string
	ContentHash string
	FileStatus  FileStatus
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

func IsWritableStatus(status FileStatus) bool {
	return status == "" || status == FileOK
}

// UniqueIDs returns ids without repeats, in their first order, so a
// selection that names a note twice acts on it once.
func UniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return unique
}
