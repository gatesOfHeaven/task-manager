## Context

No file storage integration exists in the codebase. `pkg/` has `redislib`, `dblib`, `mailerlib`, `workerlib` — all follow the same `var Client`, `Init()` pattern. MinIO is the target object store; it is S3-compatible, so the `minio-go` SDK is the right client.

The pre-signed URL flow (Option C) was chosen: the server never proxies file bytes, only generates short-lived signed URLs. This keeps server resource usage independent of file size.

## Goals / Non-Goals

**Goals:**
- Pre-signed PUT URL flow: server signs, client uploads directly to MinIO
- Confirmation step: server marks attachment confirmed after client signals success
- List confirmed attachments per task
- Background cleanup of `pending` rows + orphaned MinIO objects older than 1 hour
- Applies to both sprint tasks and personal tasks

**Non-Goals:**
- Pre-signed GET (download) URLs — not in this change; attachments are listed with metadata only
- File size or type validation (deferred)
- Versioning or replacing attachments
- Inline attachments in task list responses

## Decisions

**Pre-signed URL over server-proxy upload**
Server generates a `PutObject` pre-signed URL (default 15-minute expiry). Client uploads the binary directly to MinIO. Server never touches file bytes. This is the right pattern for any file size above a few KB.

Alternative: multipart form through the server. Rejected: ties up a server goroutine for the full upload duration, limits file size to available memory/disk, and couples transport concerns to business logic.

**Two-step: presign → confirm**
A `pending` attachment row is inserted at presign time with `minio_key = tasks/{taskId}/{fileId}/{filename}`. On confirm, the row is marked `confirmed`. This gives the server a record to clean up if the client never confirms.

Alternative: trust MinIO event notifications (S3 notifications). Rejected: requires additional MinIO configuration and an inbound webhook; much more infrastructure complexity for a first implementation.

**`status` column: `pending` | `confirmed`**
Simple two-state model. No `deleted` state — attachments are hard-deleted (row removed + MinIO object deleted) when the task is deleted (via `ON DELETE CASCADE`) or via the cleanup worker.

**Background worker for dangling pending rows**
`pkg/workerlib` is already present. A worker runs every 30 minutes, queries `WHERE status = 'pending' AND created_at < now() - interval '1 hour'`, deletes the MinIO object for each, then deletes the row. This bounds orphan accumulation.

**MinIO key structure: `tasks/{taskId}/{fileId}/{filename}`**
Groups by task, uses fileId (UUID) as a collision-free namespace, preserves the original filename for human readability. Bucket is a single configurable bucket (`MINIO_BUCKET`).

**`pkg/storagelib` pattern**
```go
var Client *minio.Client
func Init() { Client = minio.New(...) }
```
Same as `redislib`. Called in `main.go` alongside other Init() calls.

**Endpoint placement**
Sprint task attachments live under `internal/endpoints/projects/sprints/tasks/attachments/`.
Personal task attachments live under `internal/endpoints/users/tasks/attachments/`.
Both share the same underlying query logic — only auth middleware differs.

## Risks / Trade-offs

- **Presign expiry window**: 15-minute PUT URL. If client takes longer, the upload fails silently. Client should retry by calling presign again. Acceptable for typical file sizes.
- **Confirm without upload**: Client calls confirm but never uploaded to MinIO. The row is marked confirmed but the object doesn't exist — download attempt would fail. Mitigation: worker can HEAD-check objects and remove confirmed rows with missing objects (deferred).
- **ON DELETE CASCADE for task deletion**: When a task is deleted (soft-delete sets `deleted_at`), the `task_attachments` rows remain because the tasks row is not hard-deleted. MinIO objects will orphan unless explicitly cleaned up. Mitigation: add explicit attachment cleanup in the task delete endpoint (delete MinIO objects + rows before soft-deleting the task). Deferred to a future change.
- **minio-go dependency**: New Go module dependency. Minimal — minio-go is a pure Go client with few transitive deps.

## Migration Plan

1. Add migration `000011_task_attachments.up.sql` — create `task_attachments` table
2. Add `pkg/storagelib` and env vars
3. Add SQL queries + run `make sqlc`
4. Implement presign, confirm, list endpoints
5. Register endpoints + init storagelib in `main.go`
6. Add background worker
7. `go build ./...` to verify
