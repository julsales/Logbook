-- The trash. A deleted note or notebook becomes one trash item; its Markdown
-- files move into .trash/<id>/ inside the files folder and its notes keep
-- their rows, flashcards, summaries and quizzes until the item is restored
-- or deleted forever. original_folder is where the note or notebook was;
-- metadata_json keeps what a notebook folder cannot say (its colour and
-- favourite flag) so a restore brings it back.
CREATE TABLE IF NOT EXISTS trash_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    kind TEXT NOT NULL CHECK (kind IN ('note', 'notebook')),
    name TEXT NOT NULL,
    original_folder TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '',
    trashed_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_trash_items_trashed_at ON trash_items(trashed_at);

-- A note in the trash points at its trash item; live notes have NULL.
ALTER TABLE notes ADD COLUMN trash_item_id INTEGER;

CREATE INDEX IF NOT EXISTS idx_notes_trash_item_id ON notes(trash_item_id);
