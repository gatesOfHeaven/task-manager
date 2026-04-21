## Why

The task attachment system has no file size enforcement — clients can upload arbitrarily large files — and the `task_attachments` table has no query-optimizing indexes, making list and cleanup queries do full scans as the table grows.

## What Changes

- Add `fileSize` field to the presign request body; reject uploads exceeding 15 MB (15,728,640 bytes) at the API gate
- Store `file_size` on the `task_attachments` row for display in list responses
- Enforce size at confirm time via `StatObject` check (belt-and-suspenders against direct PUT bypasses)
- Expose `fileSize` in `AttachmentResponse`
- Add partial index on `(task_id, created_at) WHERE status = 'confirmed'` for list queries
- Add partial index on `(created_at) WHERE status = 'pending'` for the cleanup worker sweep

## Capabilities

### New Capabilities

- `attachment-size-validation`: Client declares file size at presign; server gates at 15 MB, stores it, and re-validates at confirm

### Modified Capabilities

- none

## Impact

- **DB migration**: new column `file_size bigint NOT NULL` on `task_attachments`, two new partial indexes
- **SQL queries**: `InsertAttachment` gains `file_size` param; `ListConfirmedAttachments` and confirm queries include new column
- **Generated code**: `make sqlc` required after query changes
- **API contracts**: `POST /presign` body gains `fileSize`; `AttachmentResponse` gains `fileSize`
- **Both endpoint trees affected**: `projects/sprints/tasks/attachments` and `users/tasks/attachments`
