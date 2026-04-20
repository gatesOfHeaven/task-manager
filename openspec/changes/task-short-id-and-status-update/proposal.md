## Why

Sprint tasks lack human-readable identifiers, making it hard to reference tasks in conversation, PRs, and external tools. Additionally, updating a task's status requires full `task:update` permission, blocking assignees and creators from doing basic workflow progression.

## What Changes

- Projects gain a required `code` field (e.g. "EXF") set at creation time, unique per org, 2–10 uppercase letters
- Sprint tasks get a sequential `shortId` (e.g. "EXF-1") scoped per project, returned in all task responses
- A new `PATCH` endpoint allows updating only a task's status, accessible to the task creator, any assignee, or any user with `task:update` permission
- Personal tasks are unaffected (no shortId, no new status endpoint)

## Capabilities

### New Capabilities

- `project-code`: Project has a user-defined uppercase code, unique per org, used as the prefix for task short IDs
- `task-short-id`: Sprint tasks are assigned a sequential short ID (`<CODE>-<N>`) at creation time, surfaced in all task responses
- `task-status-update`: A dedicated endpoint for updating only a task's status, with ownership-based permission (creator, assignee, or role-based `task:update`)

### Modified Capabilities

- `project-create`: `CreateProjectBody` gains a required `code` field with format validation

## Impact

- **DB**: New `code` + `task_counter` columns on `projects`; new `task_number` column on `tasks`; unique constraint on `(organization, code)`
- **SQL**: `CreateProject` updated; new `IncrementProjectTaskCounter` query; `CreateTask` wrapped in transaction; `UpdateTaskStatus` wired to new endpoint
- **API**: `POST /projects` body changes (new required field); all sprint task responses gain `shortId`; new `PATCH .../tasks/{taskId}/status` endpoint
- **Schemas**: `CreateProjectBody`, `ProjectResponse`, `TaskResponse`, `TaskDetailResponse` all updated
