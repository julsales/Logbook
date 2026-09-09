package export

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"logbook/internal/platform"

	_ "modernc.org/sqlite"
)

const (
	ankiModelID = int64(1)
	ankiDeckID  = int64(1)
)

// ankiLegacy1Meta is protobuf PackageMetadata { version = VERSION_LEGACY_1 }.
var ankiLegacy1Meta = []byte{0x08, 0x01}

const ankiCollectionSchema = `
CREATE TABLE col (
  id integer PRIMARY KEY,
  crt integer NOT NULL,
  mod integer NOT NULL,
  scm integer NOT NULL,
  ver integer NOT NULL,
  dty integer NOT NULL,
  usn integer NOT NULL,
  ls integer NOT NULL,
  conf text NOT NULL,
  models text NOT NULL,
  decks text NOT NULL,
  dconf text NOT NULL,
  tags text NOT NULL
);
CREATE TABLE notes (
  id integer PRIMARY KEY,
  guid text NOT NULL,
  mid integer NOT NULL,
  mod integer NOT NULL,
  usn integer NOT NULL,
  tags text NOT NULL,
  flds text NOT NULL,
  sfld text NOT NULL,
  csum integer NOT NULL,
  flags integer NOT NULL,
  data text NOT NULL
);
CREATE TABLE cards (
  id integer PRIMARY KEY,
  nid integer NOT NULL,
  did integer NOT NULL,
  ord integer NOT NULL,
  mod integer NOT NULL,
  usn integer NOT NULL,
  type integer NOT NULL,
  queue integer NOT NULL,
  due integer NOT NULL,
  ivl integer NOT NULL,
  factor integer NOT NULL,
  reps integer NOT NULL,
  lapses integer NOT NULL,
  left integer NOT NULL,
  odue integer NOT NULL,
  odid integer NOT NULL,
  flags integer NOT NULL,
  data text NOT NULL
);
CREATE TABLE graves (usn integer NOT NULL, oid integer NOT NULL, type integer NOT NULL);
CREATE TABLE revlog (
  id integer PRIMARY KEY,
  cid integer NOT NULL,
  usn integer NOT NULL,
  ease integer NOT NULL,
  ivl integer NOT NULL,
  lastIvl integer NOT NULL,
  factor integer NOT NULL,
  time integer NOT NULL,
  type integer NOT NULL
);`

func ankiCardsForExport(cards []ankiCard, fallbackTitle, fallbackBody string) []ankiCard {
	if len(cards) == 0 {
		return []ankiCard{ankiCardFromNote(fallbackTitle, fallbackBody)}
	}
	exported := make([]ankiCard, 0, len(cards))
	for _, card := range cards {
		front := strings.TrimSpace(card.Front)
		back := strings.TrimSpace(card.Back)
		if front == "" || back == "" {
			continue
		}
		exported = append(exported, ankiCard{Front: front, Back: back})
	}
	if len(exported) == 0 {
		return []ankiCard{ankiCardFromNote(fallbackTitle, fallbackBody)}
	}
	return exported
}

func ankiCardFromNote(title, body string) ankiCard {
	front := strings.TrimSpace(title)
	if front == "" {
		front = "Note"
	}
	back := strings.TrimSpace(markdownToPlainText(body))
	return ankiCard{Front: front, Back: back}
}

func (s *Service) ExportAnkiApkg(noteID int64, destPath string) error {
	note, err := s.notes.Get(noteID)
	if err != nil {
		return err
	}

	var exportCards []ankiCard
	if s.flashcards != nil {
		cards, listErr := s.flashcards.ListByNote(noteID)
		if listErr != nil {
			return listErr
		}
		raw := make([]ankiCard, 0, len(cards))
		for _, card := range cards {
			raw = append(raw, ankiCard{Front: card.Front, Back: card.Back})
		}
		exportCards = ankiCardsForExport(raw, note.Title, note.BodyMarkdown)
	} else {
		exportCards = ankiCardsForExport(nil, note.Title, note.BodyMarkdown)
	}

	safePath, err := validateExportPath(destPath)
	if err != nil {
		return fmt.Errorf("export anki apkg: %w", err)
	}

	payload, err := buildAnkiApkg(exportCards)
	if err != nil {
		return fmt.Errorf("export anki apkg: %w", err)
	}
	if err := platform.AtomicReplace(safePath, payload, 0o600); err != nil {
		return fmt.Errorf("export anki apkg: %w", err)
	}
	return s.recordExport("anki-apkg", filepath.Base(safePath))
}

func buildAnkiApkg(cards []ankiCard) ([]byte, error) {
	collection, err := createCollectionDB(cards)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	if err := writeZipEntry(zw, "collection.anki2", collection); err != nil {
		return nil, err
	}
	// Anki expects media to be a JSON object mapping numeric filenames to media names.
	if err := writeZipEntry(zw, "media", []byte("{}")); err != nil {
		return nil, err
	}
	// Anki treats a present `meta` entry as protobuf PackageMetadata
	// (rslib import_export/package/meta.rs). Field 1 = Version, varint 1 =
	// VERSION_LEGACY_1 (collection.anki2 + JSON media). JSON meta is rejected.
	if err := writeZipEntry(zw, "meta", ankiLegacy1Meta); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("close apkg zip: %w", err)
	}
	return buf.Bytes(), nil
}

func writeZipEntry(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return fmt.Errorf("create zip entry %q: %w", name, err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write zip entry %q: %w", name, err)
	}
	return nil
}

func createCollectionDB(cards []ankiCard) ([]byte, error) {
	tmp, err := os.CreateTemp("", "logbook-anki-*.anki2")
	if err != nil {
		return nil, fmt.Errorf("create temp collection db: %w", err)
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	defer os.Remove(tmpPath)

	db, err := sql.Open("sqlite", tmpPath)
	if err != nil {
		return nil, fmt.Errorf("open collection db: %w", err)
	}
	defer db.Close()

	if err := createAnkiCollectionSchema(db); err != nil {
		return nil, err
	}

	now := time.Now()
	// Legacy Anki units: col.crt / notes.mod / cards.mod are Unix seconds;
	// col.mod and col.scm are Unix milliseconds.
	nowSecs := now.Unix()
	nowMillis := now.UnixMilli()

	if err := insertAnkiCollectionMetadata(db, nowSecs, nowMillis); err != nil {
		return nil, err
	}
	if err := insertAnkiNotesAndCards(db, cards, nowSecs); err != nil {
		return nil, err
	}

	if err := db.Close(); err != nil {
		return nil, fmt.Errorf("close collection db: %w", err)
	}
	return os.ReadFile(tmpPath)
}

func createAnkiCollectionSchema(db *sql.DB) error {
	if _, err := db.Exec(ankiCollectionSchema); err != nil {
		return fmt.Errorf("create collection schema: %w", err)
	}
	return nil
}

func insertAnkiCollectionMetadata(db *sql.DB, nowSecs, nowMillis int64) error {
	confJSON := `{"nextPos":1,"est":3,"fcoll":1,"curDeck":1,"curModel":1,"creationOffset":0,"collapseTime":1200,"addToCur":true,"activeDecks":[1],"newSpread":0,"dueCounts":true,"schedVer":2,"sortType":"noteFld","timeLim":0,"sortBackwards":false,"dayLearnFirst":false}`
	modelsJSON := `{"1":{"id":1,"name":"Basic","type":0,"mod":0,"usn":0,"sortf":0,"did":1,"tmpls":[{"name":"Card 1","ord":0,"qfmt":"{{Front}}","afmt":"{{FrontSide}}\n\n<hr id=answer>\n\n{{Back}}","did":null,"bqfmt":"","bafmt":""}],"flds":[{"name":"Front","ord":0,"media":[]},{"name":"Back","ord":1,"media":[]}],"css":".card { font-family: arial; font-size: 20px; }","latexPre":"","latexPost":"","latexsvg":false,"tags":[]}}`
	decksJSON := `{"1":{"id":1,"mod":0,"name":"Default","usn":0,"desc":"","dyn":0,"conf":1,"collapsed":false,"browserCollapsed":false,"extendNew":0,"extendRev":0,"newToday":[0,0],"revToday":[0,0],"lrnToday":[0,0],"timeToday":[0,0]}}`
	dconfJSON := `{"1":{"id":1,"mod":0,"name":"Default","usn":0,"maxTaken":60,"autoAnswer":0,"timer":0,"replayq":true,"new":{"bury":false,"delays":[1,10],"initialFactor":2500,"ints":[1,4,0],"order":1,"perDay":20},"rev":{"bury":false,"ease4":1.3,"ivlFct":1,"maxIvl":36500,"minSpace":1,"perDay":200},"lapse":{"delays":[10],"leechAction":0,"leechFails":8,"minInt":1,"mult":0},"dyn":false,"newMix":0,"newPerDayMinimum":0,"interdayLearningMix":0,"reviewOrder":0}}`

	if _, err := db.Exec(
		`INSERT INTO col (id, crt, mod, scm, ver, dty, usn, ls, conf, models, decks, dconf, tags) VALUES (1, ?, ?, ?, 11, 0, 0, 0, ?, ?, ?, ?, '{}')`,
		nowSecs, nowMillis, nowMillis, confJSON, modelsJSON, decksJSON, dconfJSON,
	); err != nil {
		return fmt.Errorf("insert collection row: %w", err)
	}
	return nil
}

func insertAnkiNotesAndCards(db *sql.DB, cards []ankiCard, nowSecs int64) error {
	var noteID int64 = 1
	var cardID int64 = 1
	for _, card := range cards {
		guid, err := newAnkiGUID()
		if err != nil {
			return err
		}
		flds := card.Front + "\x1f" + card.Back
		if _, err := db.Exec(
			`INSERT INTO notes (id, guid, mid, mod, usn, tags, flds, sfld, csum, flags, data) VALUES (?, ?, ?, ?, 0, '', ?, ?, 0, 0, '')`,
			noteID, guid, ankiModelID, nowSecs, flds, card.Front,
		); err != nil {
			return fmt.Errorf("insert note: %w", err)
		}
		if _, err := db.Exec(
			`INSERT INTO cards (id, nid, did, ord, mod, usn, type, queue, due, ivl, factor, reps, lapses, left, odue, odid, flags, data) VALUES (?, ?, ?, 0, ?, 0, 0, 0, 0, 0, 2500, 0, 0, 0, 0, 0, 0, '')`,
			cardID, noteID, ankiDeckID, nowSecs,
		); err != nil {
			return fmt.Errorf("insert card: %w", err)
		}
		noteID++
		cardID++
	}
	return nil
}

func newAnkiGUID() (string, error) {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate anki guid: %w", err)
	}
	return hex.EncodeToString(buf[:]), nil
}
