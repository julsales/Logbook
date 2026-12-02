-- Rolling summary of the older part of a general-chat conversation (ADR 0038).
-- summary_through_message_id is the last message folded into summary; later
-- messages are sent to the model verbatim.
ALTER TABLE general_chat_threads ADD COLUMN summary TEXT NOT NULL DEFAULT '';
ALTER TABLE general_chat_threads ADD COLUMN summary_through_message_id INTEGER NOT NULL DEFAULT 0;
