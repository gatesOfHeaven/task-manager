## Why

Tasks can be created and listed but there is no way to assign them to users — the `task_assignees` table and queries exist in the DB layer but are completely unused by the API. This makes the task management workflow incomplete for any team-based use.

## What Changes

- Add optional `assigneeIds` array to task creation bodies (sprint and personal tasks)
- Add optional `assigneeIds` array to task update bodies with replace-all semantics (unassign all, then re-assign)
- Add `assignees: [{id, name}]` to task list and response payloads, fetched via a single `json_agg` query (no N+1)
- Update `ListTasksBySprint`, `ListMyTasks`, and `ListRootTasksBySprint` queries to LEFT JOIN `task_assignees` + `users`, grouping by task ID

## Capabilities

### New Capabilities

- `task-assignees`: Assign one or more users to a task at creation or update time; assignees are embedded in task responses as `[{id, name}]`

### Modified Capabilities

- `sprint-task-create`: Creation now accepts optional `assigneeIds`
- `sprint-task-update`: Update now accepts optional `assigneeIds` (replace-all)
- `sprint-task-list`: List response now includes `assignees` per task
- `personal-tasks`: Create, update, and list for personal tasks gain the same assignee fields

## Impact

- **Modified files**: `internal/resources/schemas/task.go`, `internal/endpoints/projects/sprints/tasks/create.go`, `internal/endpoints/projects/sprints/tasks/update.go`, `internal/endpoints/projects/sprints/tasks/list.go`, `internal/endpoints/users/tasks/create.go`, `internal/endpoints/users/tasks/update.go`, `internal/endpoints/users/tasks/list.go`, `.sql/queries/tasks.sql`
- **Generated**: `internal/db/tasks.sql.go` (after `make sqlc`)
- **No new tables or migrations** — `task_assignees` table already exists
- **No breaking changes** — `assignees` field is additive to existing responses; `assigneeIds` on create/update is optional
