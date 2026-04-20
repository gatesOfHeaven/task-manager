## 1. Schemas

- [x] 1.1 Add `SprintTaskPathParams` struct to `internal/resources/schemas/sprint.go` combining `orgId`, `projectId`, `sprintId`, and `taskId` path params
- [x] 1.2 Add `CreateSprintTaskBody` struct (fields: `title`, `status_id`, `parent_id`, `description`) — no `sprint_id` field
- [x] 1.3 Add `UpdateSprintTaskBody` struct (fields: `title`, `description`, `status_id`) — omits `sprint_id` and `pr_id`

## 2. List Handler

- [x] 2.1 Create `internal/endpoints/projects/sprints/tasks/list.go` implementing `ListSprintTasksEndpoint`
- [x] 2.2 Parse and validate `sprintId` from path; return `400` on bad UUID
- [x] 2.3 Call `GetSprintByID` and verify `sprint.Project == projectId`; return `404` if mismatch or not found
- [x] 2.4 Check project membership and `task:read` permission; return `403` on failure
- [x] 2.5 Call `ListTasksBySprint(ctx, sprintID)` and map rows to `[]TaskResponse`; return `200`

## 3. Create Handler

- [x] 3.1 Create `internal/endpoints/projects/sprints/tasks/create.go` implementing `CreateSprintTaskEndpoint`
- [x] 3.2 Parse and validate `sprintId` from path; return `400` on bad UUID
- [x] 3.3 Call `GetSprintByID` and verify `sprint.Project == projectId`; return `404` if mismatch or not found
- [x] 3.4 Check project membership and `task:create` permission; return `403` on failure
- [x] 3.5 Parse `status_id` (required) and optional `parent_id`; return `400` on bad UUIDs
- [x] 3.6 Call `CreateTask` with `sprint = sprintID` from path and map result to `TaskResponse`; return `201`

## 4. Update Handler

- [x] 4.1 Create `internal/endpoints/projects/sprints/tasks/update.go` implementing `UpdateSprintTaskEndpoint`
- [x] 4.2 Parse and validate `sprintId` and `taskId` from path; return `400` on bad UUIDs
- [x] 4.3 Call `GetSprintByID` and verify `sprint.Project == projectId`; return `404` if mismatch or not found
- [x] 4.4 Call `GetTaskByID`; return `404` if not found
- [x] 4.5 Verify `task.Sprint == sprintId`; return `404` if mismatch
- [x] 4.6 Check project membership and `task:update` permission via project role; return `403` on failure
- [x] 4.7 Apply non-empty body fields onto `UpdateTaskParams` (preserve existing values for empty fields)
- [x] 4.8 Call `UpdateTask` and map result to `TaskResponse`; return `200`

## 5. Route Registration

- [x] 5.1 Import `sprinttasks "task-manager/internal/endpoints/projects/sprints/tasks"` in `internal/endpoints/base.go`
- [x] 5.2 Register `ListSprintTasksEndpoint`, `CreateSprintTaskEndpoint`, and `UpdateSprintTaskEndpoint` with `middleware.RequireAuth` in `base.go` under a `// ── Sprint Tasks` comment block
