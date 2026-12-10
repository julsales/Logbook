-- Which notebooks and notes the review leaves out. The defaults keep
-- everything in, so existing workspaces review exactly what they did before.
-- Card schedules are not touched.
ALTER TABLE notebooks ADD COLUMN out_of_review INTEGER NOT NULL DEFAULT 0;
ALTER TABLE notes ADD COLUMN out_of_review INTEGER NOT NULL DEFAULT 0;
