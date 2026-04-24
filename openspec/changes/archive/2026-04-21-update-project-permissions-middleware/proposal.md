## Why

The schema migration added granular project permissions (`project:manage_members`, `project:manage_roles`) but the route registrations in `base.go` still use `project:update` as a catch-all for member and role management. This means any user with `project:update` can manage members and roles, and conversely a user granted only `project:manage_members` cannot perform member operations — the new permissions are effectively unused.

## What Changes

- Route guard for `CreateProjectMember`, `UpdateProjectMember`, `DeleteProjectMember` changed from `project:update` → `project:manage_members`.
- Route guard for `CreateProjectRole` changed from `project:update` → `project:manage_roles`.
- Route guard for `ListProjectRoles` changed from `RequireAnyProjectPermission(create, update, delete)` → `RequireAnyProjectPermission(project:read, project:manage_roles)` (list is a read-oriented operation; anyone who can read or manage roles should see the list).

## Capabilities

### New Capabilities

### Modified Capabilities
- `project-member-me`: No requirement changes — this is a pure middleware/routing fix with no observable API contract changes. Existing permission semantics are refined, not redefined.

## Impact

- `internal/endpoints/base.go` — route registration guards for project members and project roles sections.
- No handler code changes, no schema changes, no new DB queries.
