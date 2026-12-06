-- A quiz is a saved artifact of a note (ADR 0050): a title, a kind and its
-- items. A generated quiz waits as a draft until the user confirms it.
CREATE TABLE IF NOT EXISTS quizzes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('general','enem')),
  status TEXT NOT NULL DEFAULT 'saved' CHECK (status IN ('draft','saved')),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_quizzes_note_id ON quizzes(note_id, status);

-- alternatives is a JSON array of {"text", "correct"} for multiple choice and
-- [] for a typed answer; answer is the accepted typed answer.
CREATE TABLE IF NOT EXISTS quiz_items (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  quiz_id INTEGER NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
  type TEXT NOT NULL CHECK (type IN ('multiple_choice','typed')),
  prompt TEXT NOT NULL,
  alternatives TEXT NOT NULL DEFAULT '[]',
  answer TEXT NOT NULL DEFAULT '',
  explanation TEXT NOT NULL DEFAULT '',
  enem_area TEXT NOT NULL DEFAULT '',
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_quiz_items_quiz ON quiz_items(quiz_id, sort_order);

-- An attempt runs one quiz. Its questions stay a snapshot of the items, so
-- editing the quiz later never changes a past result.
ALTER TABLE quiz_attempts ADD COLUMN quiz_id INTEGER NULL REFERENCES quizzes(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_quiz_attempts_quiz_id ON quiz_attempts(quiz_id);
ALTER TABLE quiz_questions ADD COLUMN item_id INTEGER NULL REFERENCES quiz_items(id) ON DELETE SET NULL;
ALTER TABLE quiz_questions ADD COLUMN item_type TEXT NOT NULL DEFAULT 'typed';
ALTER TABLE quiz_questions ADD COLUMN alternatives TEXT NOT NULL DEFAULT '[]';
ALTER TABLE quiz_questions ADD COLUMN chosen_index INTEGER NOT NULL DEFAULT -1;
ALTER TABLE quiz_questions ADD COLUMN explanation TEXT NOT NULL DEFAULT '';

-- Every earlier attempt becomes a saved quiz of its own, with the same id, so
-- its questions and result stay readable. An attempt with an ENEM area was an
-- ENEM quiz.
INSERT INTO quizzes (id, note_id, title, kind, status, created_at, updated_at)
SELECT a.id, a.note_id,
       CASE WHEN COALESCE(a.completed_at, '') = '' THEN 'Earlier quiz' ELSE 'Quiz of ' || substr(a.completed_at, 1, 10) END,
       CASE WHEN EXISTS (SELECT 1 FROM quiz_questions qq WHERE qq.attempt_id = a.id AND qq.enem_area <> '') THEN 'enem' ELSE 'general' END,
       'saved',
       CASE WHEN COALESCE(a.completed_at, '') = '' THEN CURRENT_TIMESTAMP ELSE a.completed_at END,
       CASE WHEN COALESCE(a.completed_at, '') = '' THEN CURRENT_TIMESTAMP ELSE a.completed_at END
FROM quiz_attempts a;

INSERT INTO quiz_items (quiz_id, type, prompt, answer, enem_area, sort_order, created_at, updated_at)
SELECT qq.attempt_id, 'typed', qq.prompt, qq.answer, qq.enem_area, qq.sort_order, q.created_at, q.created_at
FROM quiz_questions qq JOIN quizzes q ON q.id = qq.attempt_id
ORDER BY qq.attempt_id, qq.sort_order, qq.id;

UPDATE quiz_attempts SET quiz_id = id;
