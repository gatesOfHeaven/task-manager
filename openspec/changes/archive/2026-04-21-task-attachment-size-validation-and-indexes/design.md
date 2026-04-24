## Context

The task attachment system uses a presign → PUT → confirm flow. Currently, there is no file size gate at any layer. The `task_attachments` table grows without indexes, so `ListConfirmedAttachments` and the cleanup worker's `DeleteStalePendingAttachments` both do full scans.

Two endpoints implement the same flow: `projects/sprints/tasks/attachments` and `users/tasks/attachments`. Both must be updated in lockstep.

## Goals / Non-Goals

**Goals:**
- Enforce a 15 MB file size limit at presign (early fail) and at confirm (true enforcement)
- Store `file_size` in the DB and return it in list/confirm responses
- Add partial indexes to make list queries and cleanup O(matched rows), not O(table)

**Non-Goals:**
- Per-organization or per-project configurable limits (static 15 MB for now)
- MIME type validation beyond what the client already declares
- Streaming virus/malware scanning

## Decisions

### Validate at both presign and confirm

**Decision**: Reject at presign if declared `fileSize > 15 MB`, and re-check via `StatObject` at confirm.

**Rationale**: The presign gate is a UX fast-fail — it catches the common honest mistake. The confirm gate is the real enforcement — a client that calls presign with a valid size and then uploads something larger will still be rejected. Without the confirm check, the size limit is bypassable by anyone who calls MinIO directly.

**Alternative considered**: Only validate at confirm. Rejected because it allows large files to land in MinIO and sit there until the confirm call (or cleanup), wasting storage.

### Store file_size as a NOT NULL column

**Decision**: Add `file_size bigint NOT NULL` to `task_attachments`, populated from the presign request body.

**Rationale**: Needed to display file size in list responses without an extra `StatObject` call per attachment. The declared size at presign is confirmed to be accurate (within tolerance) at confirm time, so it's reliable to store.

### Partial indexes over composite indexes

**Decision**: Use `WHERE status = 'confirmed'` and `WHERE status = 'pending'` partial indexes rather than a composite index on `(task_id, status, ...)`.

**Rationale**: Status is binary and the two populations (confirmed = permanent, pending = transient) have completely different query shapes. Partial indexes are smaller, faster to scan, and more accurate. A composite index on `(task_id, status)` would cover both queries but be larger and less selective for the cleanup query which needs `created_at` ordering across all pending rows.

## Risks / Trade-offs

- **Declared size ≠ actual size**: A client could declare 1 byte and upload 14 MB. The confirm gate catches this — `StatObject` returns the real size. The risk window is just the time between PUT and confirm.
- **15 MB limit is static**: Stored as a constant. If different orgs need different limits, this needs a config table. Acceptable for now.
- **Both endpoint trees must stay in sync**: `projects/sprints/tasks/attachments` and `users/tasks/attachments` share schema types but are separate handler files. A change to one without the other will cause inconsistency. Addressed by updating both in the same task.

## Migration Plan

1. Write migration `000013_task_attachments_size_indexes.up.sql`:
   - `ALTER TABLE task_attachments ADD COLUMN file_size bigint NOT NULL DEFAULT 0`
   - Update existing rows if any (set to 0 — unknown legacy size)
   - `ALTER TABLE task_attachments ALTER COLUMN file_size DROP DEFAULT` (enforce NOT NULL for new rows)
   - Create two partial indexes
2. Update `.sql/queries/task_attachments.sql`
3. Run `make sqlc`
4. Update schema types and both endpoint trees
5. Rollback: `000013_task_attachments_size_indexes.down.sql` drops column and indexes
