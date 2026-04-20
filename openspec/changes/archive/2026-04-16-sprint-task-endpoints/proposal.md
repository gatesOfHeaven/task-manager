## Why

Sprint boards need to surface tasks within a sprint so users can view, create, and update them — including dragging tasks between columns (status changes). Without these endpoints the frontend cannot render or interact with a sprint's task list.

## What Changes

- New `GET /organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` endpoint to list all tasks belonging to a sprint
- New `POST /organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` endpoint to create a task directly inside a sprint
- New `PUT /organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{id}` endpoint to update a task (title, description, assignee, tags, priority, and status — enabling drag-to-column on the board)

## Capabilities

### New Capabilities

- `sprint-task-list`: List tasks that belong to a specific sprint, with filtering support
- `sprint-task-create`: Create a new task scoped to a sprint
- `sprint-task-update`: Update any field of a task within a sprint, including status (drag-to-column)

### Modified Capabilities

<!-- No existing spec-level requirements are changing -->

## Impact

- **New files**: handlers under `internal/endpoints/projects/sprints/tasks/`
- **Database**: queries against existing `tasks` table filtered by `sprint_id`; sqlc-generated code via `.sql/queries/tasks.sql`
- **Route registration**: `internal/endpoints/base.go` needs three new routes wired under the sprints sub-router
- **Schemas**: reuses / extends existing task schema in `internal/resources/schemas/task.go`
