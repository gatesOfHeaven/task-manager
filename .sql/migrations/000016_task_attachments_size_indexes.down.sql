DROP INDEX IF EXISTS idx_task_attachments_confirmed_task;
DROP INDEX IF EXISTS idx_task_attachments_pending_created;
ALTER TABLE task_attachments DROP COLUMN IF EXISTS file_size;
