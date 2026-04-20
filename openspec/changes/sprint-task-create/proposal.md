## Why

The task manager has sprint and project infrastructure in place but exposes no endpoint for creating tasks within a sprint. Callers cannot associate new tasks with sprints via the API, leaving the core sprint planning workflow incomplete.

## What Changes

- New `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` endpoint
- New `TaskResponse` schema capturing task fields (id, sprint, parent, title, status, description, created_by, created_at)
- New `CreateSprintTaskBody` request schema (title, status_id, description, parent_id)
- Sprint validation: resolve sprint by `sprintId`, verify it belongs to `projectId`, return 404 if not found or mismatched
- Permission check via existing `ProjectTaskPermissionMiddleware(TaskPermissionTaskCreate)`

## Capabilities

### New Capabilities
- `sprint-task-create`: Create a new task bound to a sprint via `POST .../sprints/{sprintId}/tasks`, guarded by `task:create` project role permission

### Modified Capabilities

## Impact

- **Endpoints**: 1 new handler in a new `internal/endpoints/projects/sprints/tasks/` package (or inline under projects)
- **Schemas**: New `internal/resources/schemas/task.go` with `TaskResponse` and `CreateSprintTaskBody`
- **Routing**: Registration in `internal/endpoints/base.go`
- **DB**: Uses existing `CreateTask` and `GetSprintByID` queries — no migration needed
