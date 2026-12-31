-- 0012_passage_mistake_columns.sql
-- The passage_mistakes columns originally named wrong/correction actually
-- store the CORRECT phrase (the one found in the passage text) and the WRONG
-- phrase (the replacement the player sees). Rename them so the column names
-- match the data they hold.
--
-- Seed file 0004 still writes the old column names; it always runs before
-- this rename, so fresh databases end up in the same shape as upgraded ones.

ALTER TABLE passage_mistakes RENAME COLUMN wrong TO correct_phrase;
ALTER TABLE passage_mistakes RENAME COLUMN correction TO wrong_phrase;