## Context

The `task_assignees` table and its full set of sqlc queries (`AssignTask`, `UnassignTask`, `UnassignAllFromTask`, `ListTaskAssignees`, `ListTasksAssignedToUser`) already exist in the DB layer. No migration is needed. The gap is purely at the API layer: endpoints don't accept assignee input and don't return assignee data in responses.

Task list queries currently return a flat `[]db.Task`. Adding assignees per task without N+1 requires query changes.

## Goals / Non-Goals

**Goals:**
- Accept `assigneeIds` on task create and update (sprint + personal)
- Return `assignees: [{id, name}]` on all task list and response payloads
- Single-query approach: no extra round trips per task for assignee data
- Replace-all semantics on update: simpler, idempotent

**Non-Goals:**
- Assignee validation against org/project membership (any user ID accepted if it exists)
- Partial add/remove assignee endpoints (replace-all covers the use case)
- Avatar or email in assignee objects (id + name only)
- Notification on assignment

## Decisions

**json_agg over N+1 or separate batch query**
The list queries will use `LEFT JOIN task_assignees ta ON ta.task_id = t.id LEFT JOIN users u ON u.id = ta.user_id` with `json_agg(json_build_object('id', u.id, 'name', u.name) ORDER BY ta.created_at ASC) FILTER (WHERE ta.user_id IS NOT NULL)` and `GROUP BY t.id`. This returns each task once with an embedded JSON array of assignees. sqlc generates this column as `json.RawMessage`; the endpoint unmarshals it into `[]AssigneeResponse`. This is consistent with how the codebase handles aggregated sub-objects elsewhere.

Alternative considered: fetch all assignees for the task ID set in a second query and stitch in Go. Rejected: adds a round trip and stitching logic in endpoint code, which contradicts the single-query SQL convention.

**Replace-all on update**
On update, the endpoint calls `UnassignAllFromTask` then `AssignTask` for each ID in the new list. This is atomic enough for the use case (no concurrent reassignment expected) and keeps the API surface minimal — no separate add/remove endpoints needed.

Alternative: individual add/remove endpoints. Rejected: unnecessary complexity for a settings-style UI where the full list is always submitted.

**AssigneeResponse as a named schema type**
A new `AssigneeResponse` struct `{ID pgtype.UUID \`json:"id"\`, Name string \`json:"name"\`}` is added to `internal/resources/schemas/task.go`. `TaskResponse` gains an `Assignees []AssigneeResponse` field. Endpoints unmarshal the `json.RawMessage` from the DB row into this type.

**assigneeIds validation**
Each string in the `assigneeIds` array is validated as a UUID via `dblib.ParseUUID`. Invalid UUIDs return 422. Non-existent user UUIDs will fail at the DB `INSERT` level (foreign key constraint) — the endpoint returns 500 in that case; explicit user-existence pre-check is out of scope.

## Risks / Trade-offs

- **json.RawMessage unmarshal in endpoint**: Adds a small deserialization step per response. Negligible for typical task list sizes. If lists grow very large, a cursor-based pagination change would be a better fix than avoiding the aggregate.
- **Replace-all race condition**: Two concurrent updates could interleave `UnassignAll` + `Assign` calls. Acceptable risk — task assignment is not a high-concurrency write path. Can be wrapped in a transaction if needed later.
- **Foreign key failure on bad user ID**: Returns 500 instead of 422. A pre-check query per assignee ID would fix this but adds N queries. Acceptable trade-off — clients are expected to submit valid user IDs from their user search results.
