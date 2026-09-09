package export

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"logbook/internal/flashcards"
	"logbook/internal/notes"
	"logbook/internal/review"
	"logbook/internal/testing/dbtest"

	_ "modernc.org/sqlite"
)

func openApkgCollection(t *testing.T, apkgPath string) *sql.DB {
	t.Helper()

	reader, err := zip.OpenReader(apkgPath)
	if err != nil {
		t.Fatalf("zip.OpenReader() error = %v", err)
	}
	defer reader.Close()

	var collectionReader io.ReadCloser
	for _, file := range reader.File {
		if file.Name == "collection.anki2" {
			collectionReader, err = file.Open()
			if err != nil {
				t.Fatalf("open collection.anki2 error = %v", err)
			}
			break
		}
	}
	if collectionReader == nil {
		t.Fatal("collection.anki2 not found in apkg")
	}
	defer collectionReader.Close()

	tmp, err := os.CreateTemp(t.TempDir(), "collection-*.anki2")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	tmpPath := tmp.Name()
	if _, err := io.Copy(tmp, collectionReader); err != nil {
		t.Fatalf("copy collection error = %v", err)
	}
	if err := tmp.Close(); err != nil {
		t.Fatalf("close temp collection error = %v", err)
	}

	db, err := sql.Open("sqlite", tmpPath)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestExportAnkiApkgCreatesZipWithExpectedFiles(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	exportSvc := NewService(notesSvc, provider, nil)

	created, err := notesSvc.Create("Mitochondria", "# Title\n\nBody paragraph.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "mitochondria.apkg")
	if err := exportSvc.ExportAnkiApkg(created.ID, dest); err != nil {
		t.Fatalf("ExportAnkiApkg() error = %v", err)
	}

	reader, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatalf("zip.OpenReader() error = %v", err)
	}
	defer reader.Close()

	names := make(map[string]bool, len(reader.File))
	for _, file := range reader.File {
		names[file.Name] = true
	}
	for _, want := range []string{"collection.anki2", "media", "meta"} {
		if !names[want] {
			t.Fatalf("apkg missing %q, got entries %v", want, names)
		}
	}

	for _, file := range reader.File {
		if file.Name != "meta" {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatalf("open meta error = %v", err)
		}
		raw, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read meta error = %v", err)
		}
		if string(raw) == `{"type":1}` || (len(raw) > 0 && raw[0] == '{') {
			t.Fatalf("meta is JSON %q; Anki expects protobuf PackageMetadata version=1", raw)
		}
		if !bytes.Equal(raw, []byte{0x08, 0x01}) {
			t.Fatalf("meta = %x, want protobuf field1 varint 1 (08 01)", raw)
		}
	}
}

func TestExportAnkiApkgUsesCorrectTimestampUnits(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	reviewSvc := review.NewService(provider)
	flashcardSvc := flashcards.NewService(provider, reviewSvc)
	exportSvc := NewService(notesSvc, provider, flashcardSvc)

	created, err := notesSvc.Create("Timestamp Units", "body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := flashcardSvc.Create(created.ID, "Front", "Back"); err != nil {
		t.Fatalf("Create() flashcard error = %v", err)
	}

	beforeSecs := time.Now().Unix() - 2
	beforeMillis := beforeSecs * 1000

	dest := filepath.Join(t.TempDir(), "timestamps.apkg")
	if err := exportSvc.ExportAnkiApkg(created.ID, dest); err != nil {
		t.Fatalf("ExportAnkiApkg() error = %v", err)
	}

	afterSecs := time.Now().Unix() + 2
	afterMillis := afterSecs * 1000

	db := openApkgCollection(t, dest)
	var crt, colMod, scm, noteMod, cardMod int64
	if err := db.QueryRow(`SELECT crt, mod, scm FROM col LIMIT 1`).Scan(&crt, &colMod, &scm); err != nil {
		t.Fatalf("query col timestamps error = %v", err)
	}
	if err := db.QueryRow(`SELECT mod FROM notes LIMIT 1`).Scan(&noteMod); err != nil {
		t.Fatalf("query notes.mod error = %v", err)
	}
	if err := db.QueryRow(`SELECT mod FROM cards LIMIT 1`).Scan(&cardMod); err != nil {
		t.Fatalf("query cards.mod error = %v", err)
	}

	// Legacy Anki: col.crt, notes.mod, and cards.mod are Unix seconds.
	for name, got := range map[string]int64{"col.crt": crt, "notes.mod": noteMod, "cards.mod": cardMod} {
		if got < beforeSecs || got > afterSecs {
			t.Fatalf("%s = %d, want Unix seconds in [%d, %d]", name, got, beforeSecs, afterSecs)
		}
	}
	// col.mod and col.scm are Unix milliseconds.
	for name, got := range map[string]int64{"col.mod": colMod, "col.scm": scm} {
		if got < beforeMillis || got > afterMillis {
			t.Fatalf("%s = %d, want Unix milliseconds in [%d, %d]", name, got, beforeMillis, afterMillis)
		}
	}
}

func TestExportAnkiApkgStoresFlashcardFieldsInCollection(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	reviewSvc := review.NewService(provider)
	flashcardSvc := flashcards.NewService(provider, reviewSvc)
	exportSvc := NewService(notesSvc, provider, flashcardSvc)

	created, err := notesSvc.Create("Mitochondria", "fallback body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := flashcardSvc.Create(created.ID, "Front card", "Back card"); err != nil {
		t.Fatalf("Create() flashcard error = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "cards.apkg")
	if err := exportSvc.ExportAnkiApkg(created.ID, dest); err != nil {
		t.Fatalf("ExportAnkiApkg() error = %v", err)
	}

	db := openApkgCollection(t, dest)
	var flds string
	if err := db.QueryRow(`SELECT flds FROM notes LIMIT 1`).Scan(&flds); err != nil {
		t.Fatalf("query notes.flds error = %v", err)
	}
	want := "Front card\x1fBack card"
	if flds != want {
		t.Fatalf("flds = %q, want %q", flds, want)
	}
}

func TestExportAnkiApkgRejectsPathTraversal(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	exportSvc := NewService(notesSvc, provider, nil)

	created, err := notesSvc.Create("Mitochondria", "Body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	base := t.TempDir()
	dest := filepath.Join(base, "nested") + "/../../escape.apkg"
	if err := exportSvc.ExportAnkiApkg(created.ID, dest); err == nil {
		t.Fatal("ExportAnkiApkg() error = nil, want traversal rejection")
	}

	escaped := filepath.Join(filepath.Dir(base), "escape.apkg")
	if _, err := os.Stat(escaped); err == nil {
		t.Fatalf("traversal destination %q was created", escaped)
	} else if !os.IsNotExist(err) {
		t.Fatalf("Stat(%q) error = %v", escaped, err)
	}
}

func TestExportAnkiApkgEmptyFlashcardsFallbackDoesNotPanic(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	reviewSvc := review.NewService(provider)
	flashcardSvc := flashcards.NewService(provider, reviewSvc)
	exportSvc := NewService(notesSvc, provider, flashcardSvc)

	created, err := notesSvc.Create("Fallback Title", "Fallback body text.")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "fallback.apkg")
	if err := exportSvc.ExportAnkiApkg(created.ID, dest); err != nil {
		t.Fatalf("ExportAnkiApkg() error = %v", err)
	}

	db := openApkgCollection(t, dest)
	var flds string
	if err := db.QueryRow(`SELECT flds FROM notes LIMIT 1`).Scan(&flds); err != nil {
		t.Fatalf("query notes.flds error = %v", err)
	}
	want := "Fallback Title\x1fFallback body text."
	if flds != want {
		t.Fatalf("flds = %q, want %q", flds, want)
	}
}

func TestExportAnkiApkgDoesNotWriteCardFrontToRawFile(t *testing.T) {
	fixture := dbtest.NewWorkspace(t)
	provider := staticWorkspaceProvider{workspace: fixture.Workspace}
	notesSvc := notes.NewService(provider)
	reviewSvc := review.NewService(provider)
	flashcardSvc := flashcards.NewService(provider, reviewSvc)
	exportSvc := NewService(notesSvc, provider, flashcardSvc)

	created, err := notesSvc.Create("Mitochondria", "fallback body")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	const planted = "PLANTED_SECRET_FRONT_42"
	if _, err := flashcardSvc.Create(created.ID, planted, "Back card"); err != nil {
		t.Fatalf("Create() flashcard error = %v", err)
	}

	dest := filepath.Join(t.TempDir(), "secret.apkg")
	if err := exportSvc.ExportAnkiApkg(created.ID, dest); err != nil {
		t.Fatalf("ExportAnkiApkg() error = %v", err)
	}

	raw, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if strings.Contains(string(raw), planted) {
		t.Fatalf("apkg raw bytes contain planted front %q outside sqlite", planted)
	}
}
