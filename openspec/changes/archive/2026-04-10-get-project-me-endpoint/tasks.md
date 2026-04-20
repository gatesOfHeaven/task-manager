## 1. Schema

- [x] 1.1 Add `ProjectMemberMeResponse` struct to `internal/resources/schemas/project.go` with fields `Role string`, `Permissions []db.ProjectPermission`, `TaskPermissions []db.TaskPermission`

## 2. Handler

- [x] 2.1 Create `internal/endpoints/projects/me.go` with `GetProjectMeEndpoint` struct
- [x] 2.2 Implement `GetPath()` returning `/api/v1/organizations/{orgId}/projects/{projectId}/me`
- [x] 2.3 Implement `Handle()`: parse `projectId` UUID, resolve `auth_user`, call `GetProjectMember`, call `GetProjectRoleByID`, return `ProjectMemberMeResponse`
- [x] 2.4 Return HTTP 400 for invalid UUID path params, 401 for missing auth, 403 for non-member, 404 for project not found

## 3. Router Registration

- [x] 3.1 Locate where project endpoints are registered and add `GetProjectMeEndpoint` alongside the other project routes
