## 1. Database Migration

- [x] 1.1 Create `.sql/migrations/000013_task_attachments_size_indexes.up.sql`: add `file_size bigint NOT NULL DEFAULT 0` column to `task_attachments`, then drop the default (so new rows must supply the value); add partial index `(task_id, created_at) WHERE status = 'confirmed'`; add partial index `(created_at) WHERE status = 'pending'`
- [x] 1.2 Create `.sql/migrations/000013_task_attachments_size_indexes.down.sql`: drop both indexes and drop the `file_size` column

## 2. SQL Queries

- [x] 2.1 Update `InsertAttachment` in `.sql/queries/task_attachments.sql` to accept and insert `file_size`
- [x] 2.2 Update `ConfirmAttachment` query to return `file_size` in the `RETURNING` clause (it already returns `*`, verify it is included)
- [x] 2.3 Update `ListConfirmedAttachments` query to include `file_size` in the SELECT (it uses `*`, verify it is included)
- [x] 2.4 Run `make sqlc` to regenerate `internal/db/task_attachments.sql.go`

## 3. Schema Types

- [x] 3.1 Add `FileSize int64 validate:"required,min=1,max=15728640"` to `PresignAttachmentBody` in `internal/resources/schemas/task.go`
- [x] 3.2 Add `FileSize int64 json:"fileSize"` to `AttachmentResponse` in `internal/resources/schemas/task.go`

## 4. Sprint Task Attachment Endpoints

- [x] 4.1 Update `presign.go` (`projects/sprints/tasks/attachments`): validate `req.Body.FileSize <= 15_728_640`, pass `FileSize` to `InsertAttachmentParams`
- [x] 4.2 Update `confirm.go` (`projects/sprints/tasks/attachments`): after `StatObject`, check `objectInfo.Size <= 15_728_640`; if oversized, call `RemoveObject` + `DeleteAttachment` (add query if needed) and return 400; otherwise set `FileSize` on `AttachmentResponse`
- [x] 4.3 Update `list.go` (`projects/sprints/tasks/attachments`): populate `FileSize` in `AttachmentResponse` from DB row

## 5. Personal Task Attachment Endpoints

- [x] 5.1 Update `presign.go` (`users/tasks/attachments`): same changes as 4.1
- [x] 5.2 Update `confirm.go` (`users/tasks/attachments`): same changes as 4.2
- [x] 5.3 Update `list.go` (`users/tasks/attachments`): same changes as 4.3

## 6. Cleanup Query (if needed)

- [x] 6.1 If `DeleteAttachment` (by id) query does not exist in `.sql/queries/task_attachments.sql`, add it: `DELETE FROM task_attachments WHERE id = $1`; run `make sqlc`
