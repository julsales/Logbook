-- Rolling summary of the older part of a note side chat (ADR 0040), as
-- general_chat_threads got in migration 009. summary_through_message_id is the
-- last message folded into summary; later messages are sent to the model
-- verbatim.
ALTER TABLE chat_threads ADD COLUMN summary TEXT NOT NULL DEFAULT '';
ALTER TABLE chat_threads ADD COLUMN summary_through_message_id INTEGER NOT NULL DEFAULT 0;
