ALTER TABLE task_attachments ADD COLUMN file_size bigint NOT NULL DEFAULT 0;
ALTER TABLE task_attachments ALTER COLUMN file_size DROP DEFAULT;

CREATE INDEX idx_task_attachments_confirmed_task
    ON task_attachments (task_id, created_at)
    WHERE status = 'confirmed';

CREATE INDEX idx_task_attachments_pending_created
    ON task_attachments (created_at)
    WHERE status = 'pending';
