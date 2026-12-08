-- The name a person gave a general-chat conversation (ADR 0057). Empty means
-- the title comes from the first message, as before.
ALTER TABLE general_chat_threads ADD COLUMN title TEXT NOT NULL DEFAULT '';
