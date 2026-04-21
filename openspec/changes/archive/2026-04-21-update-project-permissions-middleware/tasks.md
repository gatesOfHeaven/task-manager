## 1. Project Members Guards

- [x] 1.1 Change `CreateProjectMemberEndpoint` guard from `RequireProjectPermission(ProjectPermissionProjectUpdate)` to `RequireProjectPermission(ProjectPermissionProjectManageMembers)`
- [x] 1.2 Change `UpdateProjectMemberEndpoint` guard from `RequireProjectPermission(ProjectPermissionProjectUpdate)` to `RequireProjectPermission(ProjectPermissionProjectManageMembers)`
- [x] 1.3 Change `DeleteProjectMemberEndpoint` guard from `RequireProjectPermission(ProjectPermissionProjectUpdate)` to `RequireProjectPermission(ProjectPermissionProjectManageMembers)`

## 2. Project Roles Guards

- [x] 2.1 Change `CreateProjectRoleEndpoint` guard from `RequireProjectPermission(ProjectPermissionProjectUpdate)` to `RequireProjectPermission(ProjectPermissionProjectManageRoles)`
- [x] 2.2 Change `ListProjectRolesEndpoint` guard from `RequireAnyProjectPermission(ProjectCreate, ProjectUpdate, ProjectDelete)` to `RequireAnyProjectPermission(ProjectPermissionProjectRead, ProjectPermissionProjectManageRoles)`
