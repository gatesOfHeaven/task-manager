## 1. Database Migration

- [x] 1.1 Create `000007_user_scoped_statuses_tags.up.sql` — make `statuses.organization` nullable, add `statuses.user_id` FK, add CHECK constraint
- [x] 1.2 Create `000007_user_scoped_statuses_tags.down.sql` — reverse the ALTER statements
- [x] 1.3 Apply migration locally and verify existing rows satisfy the CHECK constraint

## 2. SQL Queries

- [x] 2.1 Add `CreateUserStatus` query to `.sql/queries/statuses.sql` (inserts with `user_id`, null org)
- [x] 2.2 Add `ListStatusesByUser` query to `.sql/queries/statuses.sql`
- [x] 2.3 Make `tags.organization_id` nullable, add `tags.user_id` FK to migration (up/down)
- [x] 2.4 Add `CreateUserTag` query to `.sql/queries/tags.sql` (inserts with `user_id`, null org)
- [x] 2.5 Add `ListTagsByUser` query to `.sql/queries/tags.sql`
- [x] 2.6 Add `ListMyTasks` query to `.sql/queries/tasks.sql` — UNION of created_by + assigned_to, deduped, ordered by created_at desc
- [x] 2.7 Run `sqlc generate` to regenerate `statuses.sql.go`, `tags.sql.go`, `tasks.sql.go`

## 3. Schema Types

- [x] 3.1 Create `internal/resources/schemas/sprint.go` — path params, request bodies, response types
- [x] 3.2 Create `internal/resources/schemas/task.go` — path params, request bodies (create, update, patch status), response types (task, assignee, tag)
- [x] 3.3 Add status schema types to `internal/resources/schemas/organization.go` (or new `status.go`) — create body, response
- [x] 3.4 Add tag schema types — create body, response

## 4. Sprint Endpoints

- [x] 4.1 Create `internal/endpoints/projects/sprints/create.go` — `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints`
- [x] 4.2 Create `internal/endpoints/projects/sprints/list.go` — `GET .../sprints` with optional `?active=true`
- [x] 4.3 Create `internal/endpoints/projects/sprints/get.go` — `GET .../sprints/{sprintId}`
- [x] 4.4 Create `internal/endpoints/projects/sprints/update.go` — `PUT .../sprints/{sprintId}`
- [x] 4.5 Create `internal/endpoints/projects/sprints/delete.go` — `DELETE .../sprints/{sprintId}`

## 5. Status Endpoints

- [x] 5.1 Create `internal/endpoints/organizations/statuses/create.go` — `POST /api/v1/organizations/{orgId}/statuses`
- [x] 5.2 Create `internal/endpoints/organizations/statuses/list.go` — `GET /api/v1/organizations/{orgId}/statuses`
- [x] 5.3 Create `internal/endpoints/statuses/create.go` — `POST /api/v1/statuses` (user-scoped)
- [x] 5.4 Create `internal/endpoints/statuses/list.go` — `GET /api/v1/statuses` (my personal statuses)
- [x] 5.5 Create `internal/endpoints/statuses/get.go` — `GET /api/v1/statuses/{statusId}` with ownership check
- [x] 5.6 Create `internal/endpoints/statuses/update.go` — `PUT /api/v1/statuses/{statusId}`
- [x] 5.7 Create `internal/endpoints/statuses/delete.go` — `DELETE /api/v1/statuses/{statusId}`

## 6. Tag Endpoints

- [x] 6.1 Create `internal/endpoints/organizations/tags/create.go` — `POST /api/v1/organizations/{orgId}/tags`
- [x] 6.2 Create `internal/endpoints/organizations/tags/list.go` — `GET /api/v1/organizations/{orgId}/tags`
- [x] 6.3 Create `internal/endpoints/tags/create.go` — `POST /api/v1/tags` (user-scoped)
- [x] 6.4 Create `internal/endpoints/tags/list.go` — `GET /api/v1/tags` (my personal tags)
- [x] 6.5 Create `internal/endpoints/tags/get.go` — `GET /api/v1/tags/{tagId}` with ownership check
- [x] 6.6 Create `internal/endpoints/tags/update.go` — `PUT /api/v1/tags/{tagId}`
- [x] 6.7 Create `internal/endpoints/tags/delete.go` — `DELETE /api/v1/tags/{tagId}`

## 7. Task Endpoints

- [x] 7.1 Create `internal/endpoints/tasks/create.go` — `POST /api/v1/tasks` with in-handler sprint→project permission check
- [x] 7.2 Create `internal/endpoints/tasks/list.go` — `GET /api/v1/tasks` using `ListMyTasks`
- [x] 7.3 Create `internal/endpoints/tasks/get.go` — `GET /api/v1/tasks/{taskId}` with in-handler access check
- [x] 7.4 Create `internal/endpoints/tasks/update.go` — `PUT /api/v1/tasks/{taskId}`
- [x] 7.5 Create `internal/endpoints/tasks/patch_status.go` — `PATCH /api/v1/tasks/{taskId}/status`
- [x] 7.6 Create `internal/endpoints/tasks/delete.go` — `DELETE /api/v1/tasks/{taskId}`
- [x] 7.7 Create `internal/endpoints/tasks/subtasks.go` — `GET /api/v1/tasks/{taskId}/subtasks`

## 8. Task Assignee Endpoints

- [x] 8.1 Create `internal/endpoints/tasks/assignees/create.go` — `POST /api/v1/tasks/{taskId}/assignees`
- [x] 8.2 Create `internal/endpoints/tasks/assignees/list.go` — `GET /api/v1/tasks/{taskId}/assignees`
- [x] 8.3 Create `internal/endpoints/tasks/assignees/delete.go` — `DELETE /api/v1/tasks/{taskId}/assignees/{userId}`

## 9. Task Tag Endpoints

- [x] 9.1 Create `internal/endpoints/tasks/tags/create.go` — `POST /api/v1/tasks/{taskId}/tags`
- [x] 9.2 Create `internal/endpoints/tasks/tags/list.go` — `GET /api/v1/tasks/{taskId}/tags`
- [x] 9.3 Create `internal/endpoints/tasks/tags/delete.go` — `DELETE /api/v1/tasks/{taskId}/tags/{tagId}`

## 10. Default Status Seeding

- [x] 10.1 Update `internal/endpoints/auth/register.go` — after user insert, create 3 user-scoped statuses ("Backlog", "In Progress", "Done") in the same transaction
- [x] 10.2 Update `internal/endpoints/organizations/create.go` — after org insert, create 3 org-scoped statuses in the same transaction

## 11. Route Registration

- [x] 11.1 Register all sprint endpoints in `internal/endpoints/base.go` with appropriate middleware
- [x] 11.2 Register all status endpoints (org-scoped and user-scoped)
- [x] 11.3 Register all tag endpoints (org-scoped and user-scoped)
- [x] 11.4 Register all task endpoints with `RequireAuth` only (permission checks are in-handler)
- [x] 11.5 Register task assignee and task tag endpoints
