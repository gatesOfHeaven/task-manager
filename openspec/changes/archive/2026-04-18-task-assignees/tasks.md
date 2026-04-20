## 1. SQL Queries

- [x] 1.1 Update `ListTasksBySprint` in `.sql/queries/tasks.sql` to `LEFT JOIN task_assignees ta ON ta.task_id = t.id LEFT JOIN users u ON u.id = ta.user_id`, add `json_agg(json_build_object('id', u.id, 'name', u.name) ORDER BY ta.created_at ASC) FILTER (WHERE ta.user_id IS NOT NULL)` as `assignees`, and `GROUP BY t.id`
- [x] 1.2 Apply the same `LEFT JOIN` + `json_agg` + `GROUP BY` pattern to `ListRootTasksBySprint` in `.sql/queries/tasks.sql`
- [x] 1.3 Apply the same pattern to `ListMyTasks` in `.sql/queries/tasks.sql`
- [x] 1.4 Run `make sqlc` to regenerate `internal/db/`

## 2. Schemas

- [x] 2.1 Add `AssigneeResponse` struct to `internal/resources/schemas/task.go` with fields `ID pgtype.UUID \`json:"id"\`` and `Name string \`json:"name"\``
- [x] 2.2 Add `Assignees []AssigneeResponse \`json:"assignees"\`` field to `TaskResponse` in `internal/resources/schemas/task.go`
- [x] 2.3 Add `AssigneeIDs []string \`json:"assigneeIds"\`` (optional) to `CreateSprintTaskBody`
- [x] 2.4 Add `AssigneeIDs []string \`json:"assigneeIds"\`` (optional) to `UpdateSprintTaskBody`
- [x] 2.5 Add `AssigneeIDs []string \`json:"assigneeIds"\`` (optional) to `CreatePersonalTaskBody`
- [x] 2.6 Add `AssigneeIDs []string \`json:"assigneeIds"\`` (optional) to `UpdatePersonalTaskBody`
- [x] 2.7 Fix remaining snake_case json tags in `task.go` to camelCase (`statusId`, `parentId`, `createdBy`, `createdAt`, `updatedAt`)

## 3. Response Helper

- [x] 3.1 Update `taskResponse()` helper in `internal/endpoints/users/tasks/response.go` (or equivalent) to accept `json.RawMessage` assignees from the new query result type and unmarshal into `[]AssigneeResponse`, defaulting to empty slice if null

## 4. Sprint Task Create

- [x] 4.1 In `internal/endpoints/projects/sprints/tasks/create.go`, after `CreateTask` succeeds, parse each `req.Body.AssigneeIDs` entry via `dblib.ParseUUID` (return 422 on failure) and call `q.AssignTask` for each valid UUID
- [x] 4.2 Populate `Assignees` in the create response by unmarshalling the assignees from a post-create `ListTaskAssignees` call (or build from the input directly for efficiency)

## 5. Sprint Task Update

- [x] 5.1 In `internal/endpoints/projects/sprints/tasks/update.go`, if `req.Body.AssigneeIDs` is non-nil, call `q.UnassignAllFromTask(taskID)` then call `q.AssignTask` for each new UUID (parse + 422 on invalid)

## 6. Sprint Task List

- [x] 6.1 Update `internal/endpoints/projects/sprints/tasks/list.go` to use the new query result type (which includes `Assignees json.RawMessage`), unmarshal into `[]AssigneeResponse` per task, and populate `TaskResponse.Assignees`

## 7. Personal Task Create

- [x] 7.1 In `internal/endpoints/users/tasks/create.go`, apply the same assignee-insert logic as task 4.1 after `CreatePersonalTask` succeeds

## 8. Personal Task Update

- [x] 8.1 In `internal/endpoints/users/tasks/update.go`, apply the same replace-all assignee logic as task 5.1

## 9. Personal Task List

- [x] 9.1 Update `internal/endpoints/users/tasks/list.go` to use the updated `ListMyTasks` result type and populate `Assignees` per task

## 10. Verification

- [x] 10.1 Run `go build ./...` and confirm no compilation errors
