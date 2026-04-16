ALTER TABLE tasks ADD COLUMN recurrence JSONB DEFAULT NULL;

CREATE INDEX idx_tasks_recurrence ON tasks USING GIN (recurrence);