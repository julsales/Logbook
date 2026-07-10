package notes

type Note struct {
	ID           int64
	Title        string
	BodyMarkdown string
	Source       string
	SourcePath   string
	CreatedAt    string
	UpdatedAt    string
}

type Summary struct {
	ID         int64
	Title      string
	Preview    string
	UpdatedAt  string
	Source     string
	SourcePath string
}

type FileStatus string

const (
	FileOK     FileStatus = "ok"
	FileMissing FileStatus = "missing"
)

type ReconcileResult struct {
	Reconciled int
	Missing    int
}
