## Context

Tasks in the system already have a `sprint` foreign key. The sprint model lives under `/api/v1/organizations/{orgId}/projects/{projectId}/sprints`. The new endpoints bring task operations into the sprint-scoped URL hierarchy so callers don't have to pass `sprint_id` in the body — it comes from the path, and the sprint's project determines authorisation.

Relevant existing infrastructure:
- `ListTasksBySprint` sqlc query already filters `tasks` by `sprint = $1`
- `SprintPathParams` schema covers `orgId / projectId / sprintId`
- `TaskResponse` schema is reused unchanged
- `ProjectTaskPermissionMiddleware` in `internal/middlewares/task.go` handles auth

## Goals / Non-Goals

**Goals:**
- `GET  /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` — list tasks in sprint
- `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` — create task bound to sprint
- `PUT  /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}` — update task (title, description, status for drag-to-column)

**Non-Goals:**
- Pagination (list returns all tasks in sprint, consistent with existing list endpoints)
- Separate PATCH endpoint for status-only
- Subtask or tag sub-resources under this path

## Decisions

### 1. New package `internal/endpoints/projects/sprints/tasks/`
Three handlers (`list.go`, `create.go`, `update.go`) mirror the existing sprint package layout. They are registered in `base.go` alongside existing sprint endpoints.

### 2. Reuse existing sqlc queries — no new SQL needed for list/update
- List: `ListTasksBySprint(ctx, sprintID)` already exists
- Create: `CreateTask` already exists — sprint is passed from the path, not the body
- Update: `UpdateTask` already exists — an extra guard verifies `existing.Sprint == sprintID`

### 3. Permission model uses `ProjectTaskPermissionMiddleware`
Handlers registered with `ProjectTaskPermissionMiddleware(db.TaskPermission*)` in `base.go`. The middleware handles project membership and task permission checks.

### 4. Sprint ownership validation on every request
Each handler calls `GetSprintByID` to confirm the sprint exists and verifies `sprint.Project == projectId`. This prevents URL-path manipulation.

### 5. `UpdateSprintTaskBody` omits `sprint_id`
The sprint is immutable from this endpoint. Task re-assignment between sprints is a separate concern.

## Risks / Trade-offs

- **Two routes to update the same task** (`PUT /tasks/{id}` vs `PUT …/sprints/{sprintId}/tasks/{taskId}`) → Both hit the same `UpdateTask` DB call; the sprint-scoped route adds an extra ownership guard.
- **No sprint membership validation beyond project role** → Consistent with rest of the sprint endpoints; project membership is the authorisation boundary.
