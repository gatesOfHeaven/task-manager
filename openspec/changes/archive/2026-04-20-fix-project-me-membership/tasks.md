## 1. Middleware

- [x] 1.1 Add `projectMembershipMiddleware` (unexported) to `internal/middlewares/project.go` — calls `ProjectContext` to load member/project/role/org/user into context, returns 403 if the user is not a project member, but does NOT check any specific permission
- [x] 1.2 Add exported `ProjectMembershipMiddleware()` wrapper function that returns `projectMembershipMiddleware` (mirrors the `OrganizationMembershipMiddleware()` pattern)

## 2. Endpoint Wiring

- [x] 2.1 In `internal/endpoints/base.go`, change `GetProjectMeEndpoint` registration from `ProjectPermissionMiddleware(db.ProjectPermissionProjectRead)` to `ProjectMembershipMiddleware()`
