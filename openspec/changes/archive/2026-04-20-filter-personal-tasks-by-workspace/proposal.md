## Why

`GET /api/v1/users/me/tasks` currently returns every task the user created or is assigned to, including sprint tasks that belong to an organization project. Personal workspace and organization work are separate concerns — mixing them pollutes the personal task list with org tasks the user happens to be assigned to.

## What Changes

- `ListMyTasks` SQL query gains an additional filter: `t.sprint IS NULL`, excluding any task that belongs to a sprint (and therefore an organization project).
- No API contract changes — same endpoint, same response shape.

## Capabilities

### New Capabilities

- `personal-task-list-filter`: Filter `ListMyTasks` to return only tasks with `sprint IS NULL`, scoping the result to the personal workspace.

### Modified Capabilities

## Impact

- `.sql/queries/tasks.sql` — `ListMyTasks` query updated
- `internal/db/tasks.sql.go` — regenerated via `make sqlc`
- No endpoint, middleware, or schema changes required
