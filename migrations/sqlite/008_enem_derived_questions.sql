CREATE TABLE IF NOT EXISTS enem_derived_questions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
  base_question_id TEXT NOT NULL REFERENCES enem_questions(id) ON DELETE CASCADE,
  area TEXT NOT NULL,
  model TEXT NOT NULL,
  question TEXT NOT NULL,
  answer TEXT NOT NULL,
  p_invalid REAL NULL,
  filter_decision TEXT NOT NULL CHECK (filter_decision IN ('approved','rejected','unfiltered')),
  filter_model TEXT NULL,
  flashcard_id INTEGER NULL REFERENCES flashcards(id) ON DELETE SET NULL,
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_enem_derived_questions_note_id ON enem_derived_questions(note_id);

ALTER TABLE flashcards ADD COLUMN enem_area TEXT NOT NULL DEFAULT '';
ALTER TABLE flashcards ADD COLUMN enem_base_question_id TEXT NOT NULL DEFAULT '';
ALTER TABLE quiz_questions ADD COLUMN enem_area TEXT NOT NULL DEFAULT '';
