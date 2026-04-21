## Why

Project roles can currently only be created and listed — there are no endpoints to update or remove them, leaving role management incomplete. This blocks admins from correcting role names/permissions or retiring obsolete roles.

## What Changes

- Add `PATCH /api/v1/organizations/{orgId}/projects/{projectId}/roles/{roleId}` to update a project role's name and permission sets.
- Add `DELETE /api/v1/organizations/{orgId}/projects/{projectId}/roles/{roleId}` to soft-delete a project role (sets `deleted_at`, record is retained).
- Both endpoints require the caller to hold `project:manage_roles` permission.
- The underlying SQL queries (`UpdateProjectRole`, `DeleteProjectRole`) already exist in the generated DB layer — only the HTTP handlers and routing are missing.

## Capabilities

### New Capabilities
- `project-role-update`: PATCH endpoint to update a project role's name, permissions, and task_permissions
- `project-role-delete`: DELETE endpoint to soft-delete a project role

### Modified Capabilities

## Impact

- New files: `internal/endpoints/projects/roles/update.go`, `internal/endpoints/projects/roles/delete.go`
- Modified: `internal/endpoints/base.go` (register two new routes with `project:manage_roles` middleware)
- Schema: `UpdateProjectRoleBody` added to `internal/resources/schemas/project.go`
- No DB migrations needed — SQL queries are already generated
