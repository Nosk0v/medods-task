ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

UPDATE tasks
SET scheduled_at = created_at
WHERE scheduled_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_at ON tasks (scheduled_at);
