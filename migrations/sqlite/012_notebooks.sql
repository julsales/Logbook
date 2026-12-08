-- App metadata for notebooks. A notebook is a folder of the workspace's
-- Markdown folder, so the folder itself is not stored here: only what the
-- folder cannot say. folder '' is Loose notes (the notes outside any folder).
CREATE TABLE IF NOT EXISTS notebooks (
    folder TEXT PRIMARY KEY,
    color TEXT NOT NULL DEFAULT '',
    favorite INTEGER NOT NULL DEFAULT 0,
    favorited_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);
