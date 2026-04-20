## Why

The `GET /projects/:orgId/:projectId/me` endpoint requires the `project:read` permission, but it should be accessible to any authenticated project member regardless of their role's permissions — the same fix already applied to `GetOrgMeEndpoint` at the org level.

## What Changes

- Add `ProjectMembershipMiddleware()` to `internal/middlewares/project.go` that verifies project membership without requiring any specific permission
- Wire `GetProjectMeEndpoint` in `internal/endpoints/base.go` to use `ProjectMembershipMiddleware()` instead of `ProjectPermissionMiddleware(project:read)`

## Capabilities

### New Capabilities
- `project-member-me-access`: Any authenticated project member can retrieve their own project membership info without needing the `project:read` permission

### Modified Capabilities
- `project-member-me`: The `/projects/:id/me` endpoint no longer requires `project:read`; now accessible to all project members

## Impact

- `internal/middlewares/project.go` — new `ProjectMembershipMiddleware` function
- `internal/endpoints/base.go` — one-line change to `GetProjectMeEndpoint` registration
- No DB changes, no new permissions, no breaking changes for existing users (they had `project:read` anyway)
