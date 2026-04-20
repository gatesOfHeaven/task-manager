## 1. Database Migration

- [x] 1.1 Create `.sql/migrations/000007_tags_statuses_ownership.up.sql`: alter `tags` (drop NOT NULL on `organization_id`, add `user_id uuid references users(id) on delete cascade`, add CHECK constraint enforcing exactly one owner)
- [x] 1.2 Add to up migration: alter `statuses` (drop NOT NULL on `organization` and `created_by`, add `is_default boolean not null default false`, add CHECK constraint)
- [x] 1.3 Add to up migration: INSERT 3 system statuses — Opened, In Progress, Done — with `is_default = true`, `organization = NULL`, `created_by = NULL`
- [x] 1.4 Create `.sql/migrations/000007_tags_statuses_ownership.down.sql`: reverse all alterations and DELETE the seeded system statuses
- [x] 1.5 Update `.sql/schema.sql` to reflect the new table definitions

## 2. SQL Queries

- [x] 2.1 Create `.sql/queries/tags.sql`: `CreateOrgTag`, `CreateUserTag`, `ListOrgTags`, `ListUserTags`, `GetTagByID`, `UpdateTag`, `DeleteTag` (soft)
- [x] 2.2 Create `.sql/queries/statuses.sql`: `CreateOrgStatus`, `CreateUserStatus`, `ListSystemStatuses`, `ListOrgStatuses` (system + org), `ListUserStatuses` (system + user), `GetStatusByID`, `UpdateStatus`, `DeleteStatus` (soft)
- [x] 2.3 Add to `.sql/queries/tasks.sql` (or create `personal_tasks.sql`): `CreatePersonalTask`, `ListTasksByUserCreatedOrAssigned`, `UpdatePersonalTask`, `DeletePersonalTask` (soft), `GetTaskByID` (if not already present)
- [x] 2.4 Run `make sqlc` to regenerate `internal/db/`

## 3. Schemas

- [x] 3.1 Create `internal/resources/schemas/tag.go`: `CreateTagBody` (name, color required), `UpdateTagBody` (name, color optional), `TagPathParams` (orgId/tagId or tagId), `TagResponse`
- [x] 3.2 Create `internal/resources/schemas/status.go`: `CreateStatusBody` (name required, description optional), `UpdateStatusBody`, `StatusPathParams`, `StatusResponse`
- [x] 3.3 Add personal task schemas to `internal/resources/schemas/task.go`: `CreatePersonalTaskBody` (title, status_id required; description, parent_id optional), `UpdatePersonalTaskBody`, `PersonalTaskPathParams` (taskId)

## 4. Org Tags Endpoints

- [x] 4.1 Create `internal/endpoints/tags/org_create.go`: POST `/api/v1/organizations/{orgId}/tags`
- [x] 4.2 Create `internal/endpoints/tags/org_list.go`: GET `/api/v1/organizations/{orgId}/tags`
- [x] 4.3 Create `internal/endpoints/tags/org_update.go`: PATCH `/api/v1/organizations/{orgId}/tags/{tagId}`
- [x] 4.4 Create `internal/endpoints/tags/org_delete.go`: DELETE `/api/v1/organizations/{orgId}/tags/{tagId}`

## 5. User Tags Endpoints

- [x] 5.1 Create `internal/endpoints/tags/user_create.go`: POST `/api/v1/users/me/tags`
- [x] 5.2 Create `internal/endpoints/tags/user_list.go`: GET `/api/v1/users/me/tags`
- [x] 5.3 Create `internal/endpoints/tags/user_update.go`: PATCH `/api/v1/users/me/tags/{tagId}`
- [x] 5.4 Create `internal/endpoints/tags/user_delete.go`: DELETE `/api/v1/users/me/tags/{tagId}`

## 6. Statuses Endpoints

- [x] 6.1 Create `internal/endpoints/statuses/system_list.go`: GET `/api/v1/statuses` (no auth required)
- [x] 6.2 Create `internal/endpoints/statuses/org_create.go`: POST `/api/v1/organizations/{orgId}/statuses`
- [x] 6.3 Create `internal/endpoints/statuses/org_list.go`: GET `/api/v1/organizations/{orgId}/statuses` (system + org)
- [x] 6.4 Create `internal/endpoints/statuses/org_update.go`: PATCH `/api/v1/organizations/{orgId}/statuses/{statusId}` (reject if `is_default = true`)
- [x] 6.5 Create `internal/endpoints/statuses/org_delete.go`: DELETE `/api/v1/organizations/{orgId}/statuses/{statusId}` (reject if `is_default = true`)
- [x] 6.6 Create `internal/endpoints/statuses/user_create.go`: POST `/api/v1/users/me/statuses`
- [x] 6.7 Create `internal/endpoints/statuses/user_list.go`: GET `/api/v1/users/me/statuses` (system + user's own)
- [x] 6.8 Create `internal/endpoints/statuses/user_update.go`: PATCH `/api/v1/users/me/statuses/{statusId}` (ownership check + reject system)
- [x] 6.9 Create `internal/endpoints/statuses/user_delete.go`: DELETE `/api/v1/users/me/statuses/{statusId}` (ownership check + reject system)

## 7. Personal Tasks Endpoints

- [x] 7.1 Create `internal/endpoints/users/tasks/create.go`: POST `/api/v1/users/me/tasks` — validate status is system or user-owned
- [x] 7.2 Create `internal/endpoints/users/tasks/list.go`: GET `/api/v1/users/me/tasks` — query created_by OR assigned
- [x] 7.3 Create `internal/endpoints/users/tasks/update.go`: PATCH `/api/v1/users/me/tasks/{taskId}` — ownership check + status validation
- [x] 7.4 Create `internal/endpoints/users/tasks/delete.go`: DELETE `/api/v1/users/me/tasks/{taskId}` — ownership check, soft delete

## 8. Status Validation on Sprint Tasks

- [x] 8.1 Update `internal/endpoints/projects/sprints/tasks/create.go`: after resolving the sprint's org, fetch the status and reject if it is user-owned and not a system default
- [x] 8.2 Update `internal/endpoints/projects/sprints/tasks/update.go`: same status validation when `status_id` is provided in the update body

## 9. Route Registration

- [x] 9.1 Register all org tag routes in `internal/endpoints/base.go` with `OrganizationPermissionMiddleware(db.OrgPermissionOrgRead)` for list, and a `TaskPermission` check for create/update/delete
- [x] 9.2 Register all user tag routes with `AuthInDBMiddleware`
- [x] 9.3 Register system statuses list route with no middleware
- [x] 9.4 Register org statuses routes with `OrganizationPermissionMiddleware(db.OrgPermissionOrgRead)` (list) and `OrganizationPermissionMiddleware(db.OrgPermissionOrgUpdate)` (create/update/delete)
- [x] 9.5 Register user statuses routes with `AuthInDBMiddleware`
- [x] 9.6 Register personal task routes with `AuthInDBMiddleware`
