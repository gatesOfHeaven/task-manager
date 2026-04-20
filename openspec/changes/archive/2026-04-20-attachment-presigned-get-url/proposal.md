## Why

Attachment list endpoints return metadata (filename, content type) but no download URL. Clients have no way to fetch the actual file without a separate mechanism. The `minio_key` is already returned by the DB query — it just gets dropped before the response is sent.

## What Changes

- `AttachmentResponse` gains a new `url` field: a presigned MinIO GET URL valid for 1 hour
- Both attachment list endpoints generate presigned URLs per attachment using the existing `storagelib.PresignClient`
- No DB changes, no new permissions, no new endpoints

## Capabilities

### New Capabilities

- `attachment-download-url`: Attachment list responses include a time-limited presigned URL clients can use to download each file directly from MinIO

### Modified Capabilities

- `task-attachments`: The list response shape gains a `url` field

## Impact

- `internal/resources/schemas/task.go` — `AttachmentResponse` struct gets `URL string` field
- `internal/endpoints/projects/sprints/tasks/attachments/list.go` — generates presigned GET URL per item
- `internal/endpoints/users/tasks/attachments/list.go` — same change for personal tasks
