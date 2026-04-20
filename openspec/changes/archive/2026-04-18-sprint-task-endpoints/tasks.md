## 1. Schemas

- [x] 1.1 Add `TaskID` field to `SprintTaskPathParams` in `internal/resources/schemas/task.go`: `TaskID string \`path:"taskId" validate:"required,uuid"\``
- [x] 1.2 Add `UpdateSprintTaskBody` struct to `internal/resources/schemas/task.go` with optional fields: `title`, `description`, `status_id`

## 2. List Handler

- [x] 2.1 Create `internal/endpoints/projects/sprints/tasks/list.go` implementing `ListSprintTasksEndpoint`
- [x] 2.2 Parse `sprintId` from path; call `GetSprintByID` and verify `sprint.Project == project.ID`; return `404` on mismatch or not found
- [x] 2.3 Call `ListTasksBySprint(ctx, sprintID)` and map rows to `[]TaskResponse`; return `200`

## 3. Update Handler

- [x] 3.1 Create `internal/endpoints/projects/sprints/tasks/update.go` implementing `UpdateSprintTaskEndpoint`
- [x] 3.2 Parse `sprintId` and `taskId` from path; call `GetSprintByID` and verify `sprint.Project == project.ID`; return `404` on mismatch or not found
- [x] 3.3 Call `GetTaskByID`; verify `task.Sprint == sprintID`; return `404` if not found or mismatch
- [x] 3.4 Apply non-empty body fields onto `UpdateTaskParams`, preserving existing values for empty fields; call `UpdateTask` and return `200` with `TaskResponse`

## 4. Route Registration

- [x] 4.1 Register `ListSprintTasksEndpoint` in `base.go` with `middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskRead)`
- [x] 4.2 Register `UpdateSprintTaskEndpoint` in `base.go` with `middlewares.ProjectTaskPermissionMiddleware(db.TaskPermissionTaskUpdate)`
