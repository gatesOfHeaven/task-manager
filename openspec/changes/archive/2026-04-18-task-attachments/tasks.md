## 1. Migration

- [x] 1.1 Create `.sql/migrations/000011_task_attachments.up.sql` — create `task_attachments` table with columns `(id uuid pk, task_id uuid not null references tasks(id) on delete cascade, uploaded_by uuid not null references users(id), filename text not null, content_type text not null, minio_key text not null unique, status text not null default 'pending' check (status in ('pending','confirmed')), created_at timestamptz not null default now())`
- [x] 1.2 Create `.sql/migrations/000011_task_attachments.down.sql` — drop `task_attachments` table

## 2. SQL Queries

- [x] 2.1 Create `.sql/queries/task_attachments.sql` with queries: `InsertAttachment` (:one, inserts pending row), `ConfirmAttachment` (:one, sets status='confirmed' where id=$1 and task_id=$2 and status='pending', returning *), `ListConfirmedAttachments` (:many, where task_id=$1 and status='confirmed' order by created_at asc), `DeleteStalePendingAttachments` (:many, delete where status='pending' and created_at < now() - interval '1 hour' returning minio_key)
- [x] 2.2 Run `make sqlc` to regenerate `internal/db/`

## 3. Storage Package

- [x] 3.1 Add `github.com/minio/minio-go/v7` to `go.mod` via `go get github.com/minio/minio-go/v7`
- [x] 3.2 Add MinIO env vars to `pkg/envlib/` config struct: `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET`, `MINIO_USE_SSL`
- [x] 3.3 Create `pkg/storagelib/base.go` with `var Client *minio.Client` and `func Init()` that connects using env vars (same pattern as `pkg/redislib/base.go`)
- [x] 3.4 Add MinIO env var examples to `.env.example`

## 4. Presign Endpoints

- [x] 4.1 Create `internal/endpoints/projects/sprints/tasks/attachments/presign.go` — POST `.../tasks/{taskId}/attachments/presign`, body `{filename, contentType}`, validate task belongs to sprint+project, generate `minio_key = tasks/{taskId}/{newUUID}/{filename}`, call `storagelib.Client.PresignedPutObject(bucket, key, 15min)`, insert pending row via `InsertAttachment`, return 201 `{fileId, uploadUrl}`
- [x] 4.2 Create `internal/endpoints/users/tasks/attachments/presign.go` — POST `/api/v1/users/me/tasks/{taskId}/attachments/presign`, same logic scoped to personal task ownership

## 5. Confirm Endpoints

- [x] 5.1 Create `internal/endpoints/projects/sprints/tasks/attachments/confirm.go` — POST `.../tasks/{taskId}/attachments/{fileId}/confirm`, call `ConfirmAttachment(fileId, taskId)`, return 404 if no row updated, return 200 with attachment object `{id, filename, contentType, createdAt}`
- [x] 5.2 Create `internal/endpoints/users/tasks/attachments/confirm.go` — same for personal tasks

## 6. List Endpoints

- [x] 6.1 Create `internal/endpoints/projects/sprints/tasks/attachments/list.go` — GET `.../tasks/{taskId}/attachments`, call `ListConfirmedAttachments(taskId)`, return 200 `[{id, filename, contentType, createdAt}]`
- [x] 6.2 Create `internal/endpoints/users/tasks/attachments/list.go` — same for personal tasks

## 7. Attachment Response Schema

- [x] 7.1 Add `AttachmentResponse` struct to `internal/resources/schemas/` with fields `ID pgtype.UUID \`json:"id"\``, `Filename string \`json:"filename"\``, `ContentType string \`json:"contentType"\``, `CreatedAt pgtype.Timestamptz \`json:"createdAt"\``
- [x] 7.2 Add `PresignResponse` struct with fields `FileID pgtype.UUID \`json:"fileId"\`` and `UploadURL string \`json:"uploadUrl"\``

## 8. Background Worker

- [x] 8.1 Add `StartAttachmentCleanup()` function in `pkg/workerlib/` (new file `attachments.go`) that runs every 30 minutes: calls `DeleteStalePendingAttachments`, then for each returned `minio_key` calls `storagelib.Client.RemoveObject(bucket, key)`

## 9. Wiring

- [x] 9.1 In `main.go`, add `storagelib.Init()` and `go workerlib.StartAttachmentCleanup()` alongside existing inits
- [x] 9.2 In `internal/endpoints/base.go`, register all 6 new endpoints with appropriate middleware:
  - Sprint task attachment endpoints: `ProjectTaskPermissionMiddleware(db.TaskPermissionTaskUpdate)` for presign+confirm, `ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead)` for list
  - Personal task attachment endpoints: `AuthInDBMiddleware` for all three

## 10. Verification

- [x] 10.1 Run `go build ./...` and confirm no compilation errors
