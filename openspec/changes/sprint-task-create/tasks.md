## 1. Schemas

- [x] 1.1 Create `internal/resources/schemas/task.go` with `CreateSprintTaskBody` (title string, status_id string, description string, parent_id string) and `TaskResponse` (id, sprint, parent, title, status, description, created_by, created_at, updated_at)

## 2. Endpoint

- [x] 2.1 Create `internal/endpoints/projects/sprints/tasks/create.go` implementing `CreateSprintTaskEndpoint` with path `GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` and method `POST`
- [x] 2.2 In the handler: parse `sprintId` from path params, call `db.GetSprintByID`, verify `sprint.Project == projectID`, return 404 if missing or mismatched
- [x] 2.3 Call `db.CreateTask` with sprint, parent, created_by (resolved user), title, status, description from body; return `201 Created` with `TaskResponse`

## 3. Routing

- [x] 3.1 Register `CreateSprintTaskEndpoint` in `internal/endpoints/base.go` with middlewares: `ProjectTaskPermissionMiddleware(TaskPermissionTaskCreate)`

## 4. Validation

- [x] 4.1 Verify `title` and `status_id` are required in `CreateSprintTaskBody` using validate tags; confirm handler returns 400 when either is missing
- [x] 4.2 Confirm `sprintId` path param is validated as UUID; return 400 on malformed input
