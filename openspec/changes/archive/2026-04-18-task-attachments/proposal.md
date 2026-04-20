## Why

Tasks have no way to attach files. Teams need to link screenshots, documents, and assets directly to tasks without routing through a third-party tool. MinIO is the chosen object store; the codebase has no storage integration yet.

## What Changes

- Add `task_attachments` table: `(id, task_id, uploaded_by, filename, content_type, minio_key, status, created_at)`
- Add `pkg/storagelib` — MinIO client following the same pattern as `pkg/redislib`
- Add new env vars: `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`, `MINIO_USE_SSL`
- Add three attachment endpoints for sprint tasks and three for personal tasks:
  - `POST .../tasks/{taskId}/attachments/presign` — generates a pre-signed MinIO PUT URL, inserts pending attachment row, returns `{fileId, uploadUrl}`
  - `POST .../tasks/{taskId}/attachments/{fileId}/confirm` — marks attachment as confirmed after client direct-upload to MinIO
  - `GET  .../tasks/{taskId}/attachments` — lists confirmed attachments for a task
- Add a background worker (via `pkg/workerlib`) that periodically deletes `pending` attachment rows older than 1 hour and removes their MinIO objects

## Capabilities

### New Capabilities

- `task-attachments`: Pre-signed URL upload flow for task file attachments stored in MinIO; separate presign, confirm, and list endpoints for both sprint and personal tasks; background cleanup of dangling pending uploads

### Modified Capabilities

*(none — attachments are not included in task list responses; they are fetched via dedicated endpoints)*

## Impact

- **New files**: `.sql/migrations/000011_task_attachments.up/down.sql`, `.sql/queries/task_attachments.sql`, `internal/db/task_attachments.sql.go` (generated), `pkg/storagelib/base.go`, `internal/endpoints/projects/sprints/tasks/attachments/` (3 files), `internal/endpoints/users/tasks/attachments/` (3 files)
- **Modified files**: `.env.example`, `main.go` (init storagelib + worker), `internal/endpoints/base.go` (register 6 new endpoints)
- **No breaking changes** — purely additive
