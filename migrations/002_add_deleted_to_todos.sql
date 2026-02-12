-- Add soft-delete flag to todos table
ALTER TABLE todos
ADD COLUMN IF NOT EXISTS deleted BOOLEAN NOT NULL DEFAULT FALSE;

-- Index to keep filtered queries fast
CREATE INDEX IF NOT EXISTS idx_todos_deleted ON todos(deleted);

