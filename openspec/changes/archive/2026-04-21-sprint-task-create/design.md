## Context

The task manager has a complete sprint and project permission model, plus a `CreateTask` SQL query, but no HTTP layer exposes task creation. This change wires up a single endpoint that creates a task bound to a specific sprint.

Existing infrastructure used:
- `db.GetSprintByID` — resolves and validates the sprint
- `db.CreateTask` — inserts the task row
- `middlewares.ProjectTaskPermissionMiddleware(TaskPermissionTaskCreate)` — enforces `task:create` permission via the existing project role mechanism
- `httplib.Provide` / `httplib.Resolve` — DI pattern already used across all endpoints

## Goals / Non-Goals

**Goals:**
- Expose `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks`
- Validate that the sprint exists and belongs to the given project before inserting
- Enforce `task:create` project role permission
- Return a `TaskResponse` with all persisted task fields

**Non-Goals:**
- Tag assignment (separate capability)
- Task assignee management (separate capability)
- Top-level (sprint-less) task creation
- Sprint CRUD endpoints

## Decisions

### 1. Sprint validation in the endpoint handler, not middleware
The sprint is a path parameter specific to this endpoint group. Rather than building a generic sprint middleware (which would be used only here for now), the handler resolves the sprint inline with `GetSprintByID` and checks `sprint.Project == projectID`.

**Alternative**: A `SprintMiddleware` that provides `db.Sprint` — deferred until more sprint-scoped endpoints exist.

### 2. Reuse `ProjectTaskPermissionMiddleware` for auth
The existing middleware already resolves project membership, loads the project role, and checks `TaskPermissions`. No new middleware is needed.

### 3. New `internal/resources/schemas/task.go` for request/response types
Task schemas don't exist yet. Adding them in a dedicated file follows the pattern used by `project.go`, `organization.go`, etc. The `CreateSprintTaskBody` captures only fields the caller controls; `sprint` is derived from the path.

### 4. No new SQL query needed
`CreateTask` already accepts all required fields. `GetSprintByID` covers sprint validation. No migration or `make sqlc` run required.

## Risks / Trade-offs

- **Two DB calls per request** (GetSprintByID + CreateTask): acceptable for a write endpoint; could be collapsed into a single INSERT with a subquery in the future if latency becomes a concern.
- **No optimistic concurrency**: if the sprint is soft-deleted between validation and insert, the task will still be created with a dangling `sprint` FK. Mitigated by the soft-delete pattern (sprint remains queryable); acceptable for v1.
