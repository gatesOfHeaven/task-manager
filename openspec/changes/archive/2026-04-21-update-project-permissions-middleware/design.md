## Context

Migration `000006` added `project:manage_members` and `project:manage_roles` to the `project_permission` enum, but `base.go` still guards all member and role write operations with `project:update`. The `ListProjectRoles` guard uses an ad-hoc combination of `(project:create, project:update, project:delete)` — none of which are semantically related to listing roles.

Current state (relevant lines in `base.go`):

| Endpoint | Current guard |
|---|---|
| CreateProjectMember | `project:update` |
| UpdateProjectMember | `project:update` |
| DeleteProjectMember | `project:update` |
| CreateProjectRole | `project:update` |
| ListProjectRoles | `RequireAnyProjectPermission(create, update, delete)` |

## Goals / Non-Goals

**Goals:**
- Wire `project:manage_members` to all member write operations.
- Wire `project:manage_roles` to the role create operation.
- Fix `ListProjectRoles` to use semantically correct permissions: `RequireAnyProjectPermission(project:read, project:manage_roles)`.

**Non-Goals:**
- Adding `UpdateProjectRole` / `DeleteProjectRole` endpoints (they don't exist yet).
- Changing handler logic — only route guard arguments in `base.go` change.
- Modifying `GetProject`, `ListProjects`, or `GetProjectMe` guards.

## Decisions

**Use dedicated `project:manage_members` for all member write ops (not per-operation granularity)**
The schema has one permission for all member management rather than separate create/update/delete permissions. Mapping all three write operations to the single `manage_members` permission is consistent with how the org layer works (`members:invite`, `members:update`, `members:delete` are separate there, but project layer chose a single permission).

**`ListProjectRoles` guard: `RequireAnyProjectPermission(project:read, project:manage_roles)`**
Listing roles is needed by anyone assigning roles (needs `project:read`) or managing roles (`project:manage_roles`). The current `(create, update, delete)` combination is semantically wrong and would block a `manage_roles`-only user from seeing the list.

## Risks / Trade-offs

- [Breaking change for existing roles] → Any project role that was relying on `project:update` to manage members will need `project:manage_members` added. This is intentional — the migration that introduced the new permission values should accompany a data migration to update existing roles if needed. Out of scope for this change.

## Migration Plan

1. Update 5 `RegisterProtectedEndpoint` calls in `internal/endpoints/base.go`.
2. No DB changes, no handler changes, no new files.
3. Rollback: revert the `base.go` changes.
