## 1. Schema

- [x] 1.1 Add `UpdateProjectRoleBody` struct to `internal/resources/schemas/project.go` with optional `name`, `permissions`, and `task_permissions` fields

## 2. Update Endpoint

- [x] 2.1 Create `internal/endpoints/projects/roles/update.go` with `UpdateProjectRoleEndpoint` struct
- [x] 2.2 Implement `GetPath()` returning `/api/v1/organizations/{orgId}/projects/{projectId}/roles/{roleId}`
- [x] 2.3 Implement `GetMethod()` returning `PATCH` and `GetSummary()` returning `"Update a project role"`
- [x] 2.4 Implement `Handle()`: parse `roleId` UUID, map permission arrays, call `db.UpdateProjectRole`, return `200 OK` with `ProjectRoleResponse` or `404` on no rows

## 3. Delete Endpoint

- [x] 3.1 Create `internal/endpoints/projects/roles/delete.go` with `DeleteProjectRoleEndpoint` struct
- [x] 3.2 Implement `GetPath()` returning `/api/v1/organizations/{orgId}/projects/{projectId}/roles/{roleId}`
- [x] 3.3 Implement `GetMethod()` returning `DELETE` and `GetSummary()` returning `"Delete a project role"`
- [x] 3.4 Implement `Handle()`: parse `roleId` UUID, call `db.DeleteProjectRole`, return `200 OK` with `ProjectRoleResponse` or `404` on no rows

## 4. Route Registration

- [x] 4.1 Register `UpdateProjectRoleEndpoint` in `internal/endpoints/base.go` with `RequireProjectPermission(db.ProjectPermissionProjectManageRoles)` middleware
- [x] 4.2 Register `DeleteProjectRoleEndpoint` in `internal/endpoints/base.go` with `RequireProjectPermission(db.ProjectPermissionProjectManageRoles)` middleware
