-- A note can keep multiple saved summaries (whole-note and selection summaries).
CREATE TABLE note_summaries_new (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
  scope TEXT NOT NULL DEFAULT 'note',
  markdown TEXT NOT NULL DEFAULT '',
  source_hash TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO note_summaries_new (note_id, scope, markdown, source_hash, created_at, updated_at)
SELECT note_id, 'note', markdown, source_hash, updated_at, updated_at
FROM note_summaries;

DROP TABLE note_summaries;
ALTER TABLE note_summaries_new RENAME TO note_summaries;
CREATE INDEX idx_note_summaries_note_id ON note_summaries(note_id, updated_at DESC, id DESC);
