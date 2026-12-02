-- Which general-chat conversation is open (ADR 0041). The thread with the
-- highest opened_order is the current one; ties, such as every thread of a
-- workspace from before this migration, fall back to the newest id, which was
-- the current conversation until now.
ALTER TABLE general_chat_threads ADD COLUMN opened_order INTEGER NOT NULL DEFAULT 0;
