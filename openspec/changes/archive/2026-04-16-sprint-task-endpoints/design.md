## Context

Tasks in the system already have a `sprint` foreign key and full CRUD lives under `/api/v1/tasks`. The sprint model lives under `/api/v1/organizations/{orgId}/projects/{projectId}/sprints`. The new endpoints bring task operations into the sprint-scoped URL hierarchy so callers don't have to pass `sprint_id` in the body — it comes from the path, and the sprint's project determines authorisation.

Relevant existing infrastructure:
- `ListTasksBySprint` sqlc query already filters `tasks` by `sprint = $1`
- `checkTaskPerm` / `checkTaskRead` helpers in `internal/endpoints/tasks/permission.go` encode project-role-based authorisation
- `SprintPathParams` schema covers `orgId / projectId / sprintId`
- `TaskResponse` schema is reused unchanged

## Goals / Non-Goals

**Goals:**
- `GET  /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` — list tasks in sprint
- `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` — create task bound to sprint
- `PUT  /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}` — update task (all fields, including status for drag-to-column)

**Non-Goals:**
- Subtask, assignee, or tag sub-resources under this path (handled by existing `/tasks/{id}/*` routes)
- Pagination (list returns all tasks in sprint, consistent with existing list endpoints)
- Separate PATCH endpoint for status-only (existing `PATCH /tasks/{id}/status` remains)

## Decisions

### 1. New package `internal/endpoints/projects/sprints/tasks/`
Three handlers (`list.go`, `create.go`, `update.go`) mirror the existing sprint package layout. They are registered in `base.go` alongside existing sprint endpoints.

**Alternatives considered:** Adding sprint-scoped handlers to the existing `tasks` package — rejected because path params differ and it would mix two URL namespaces.

### 2. Reuse existing sqlc queries — no new SQL needed for list/update
- List: `ListTasksBySprint(ctx, sprintID)` already exists
- Create: `CreateTask` already exists — sprint is passed from the path, not the body; `SprintID` is removed from the request body for this endpoint
- Update: `UpdateTask` already exists — an extra guard verifies `existing.Sprint == sprintID` before proceeding

**Alternatives considered:** Adding a `ListRootTasksBySprint` filter — deferred; callers can filter client-side. The existing query already returns all sprint tasks.

### 3. Permission model follows `checkTaskPerm` from `internal/endpoints/tasks/permission.go`
The helper is unexported inside the `tasks` package. Two options:
- **Export it** (rename to `CheckTaskPerm`, move to a shared `taskperm` package)
- **Inline equivalent logic** in the new sprint-tasks handlers using the same pattern

Decision: **inline the logic** in the new handlers. The logic is small (3 DB calls) and duplicating it avoids a refactor. A future cleanup can extract it to a shared package.

### 4. Sprint ownership validation on every request
Each handler calls `GetSprintByID` to confirm the sprint exists and then reads `sprint.Project` to match the `projectId` path param. This prevents URL-path manipulation (e.g., a sprint belonging to a different project).

### 5. `UpdateSprintTaskBody` omits `sprint_id` and `pr_id`
The sprint is immutable from this endpoint (task re-assignment between sprints is a separate concern). PR linkage stays available on the existing `/api/v1/tasks/{id}` endpoint.

## Risks / Trade-offs

- **Duplicated permission logic** → Mitigation: logic is small and well-tested via existing task endpoints; consolidation can happen in a follow-up.
- **Two routes to update the same task** (`PUT /tasks/{id}` vs `PUT …/sprints/{sprintId}/tasks/{id}`) → Mitigation: both hit the same `UpdateTask` DB call; the sprint-scoped route adds an extra ownership guard, making it strictly more constrained, not conflicting.
- **No sprint membership validation beyond project role** → Mitigation: consistent with rest of the sprint endpoints; project membership is the authorisation boundary.
