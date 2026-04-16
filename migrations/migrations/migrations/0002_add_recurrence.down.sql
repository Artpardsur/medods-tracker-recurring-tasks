DROP INDEX IF EXISTS idx_tasks_recurrence;
ALTER TABLE tasks DROP COLUMN IF EXISTS recurrence;