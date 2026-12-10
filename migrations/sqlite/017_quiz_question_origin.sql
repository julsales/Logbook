-- Where an ENEM quiz question came from: 'enem' for an original ENEM
-- question, 'generated' for one the local model wrote. Empty for every other
-- question and for those made before.
ALTER TABLE quiz_items ADD COLUMN enem_origin TEXT NOT NULL DEFAULT '';
ALTER TABLE quiz_questions ADD COLUMN enem_origin TEXT NOT NULL DEFAULT '';
