-- name: InsertAttachment :one
INSERT INTO task_attachments (task_id, uploaded_by, filename, content_type, minio_key)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetPendingAttachment :one
SELECT id, task_id, uploaded_by, filename, content_type, minio_key, status, created_at
FROM task_attachments
WHERE id = $1 AND task_id = $2 AND status = 'pending';

-- name: ConfirmAttachment :one
UPDATE task_attachments
SET status = 'confirmed'
WHERE id = $1 AND task_id = $2 AND status = 'pending'
RETURNING *;

-- name: ListConfirmedAttachments :many
SELECT id, task_id, uploaded_by, filename, content_type, minio_key, status, created_at
FROM task_attachments
WHERE task_id = $1 AND status = 'confirmed'
ORDER BY created_at ASC;

-- name: DeleteStalePendingAttachments :many
DELETE FROM task_attachments
WHERE status = 'pending' AND created_at < now() - interval '1 hour'
RETURNING minio_key;
