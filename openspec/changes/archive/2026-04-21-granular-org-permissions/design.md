## Context

The `organization_roles` table currently has a single `permissions org_permission[]` column. Three typed enums now exist in the schema: `org_permission` (`org:read`, `org:update`, `org:delete`, `org:statistics`), `org_members_permission` (`members:invite`, `members:update`, `members:delete`), and `org_roles_permission` (`roles:create`, `roles:update`, `roles:delete`). The middleware helpers (`RequireOrgPermission`, `RequireAnyOrgPermission`) check a single permission type; there are no helpers for the two new types. All member/invite/role endpoints currently reuse `OrgPermissionOrgUpdate` regardless of their actual domain.

Note: `org:create` has been removed from the `org_permission` enum. `projects.CreateProjectEndpoint` and `orgroles.ListRolesEndpoint` currently reference this removed value.

## Goals / Non-Goals

**Goals:**
- Split `organization_roles.permissions` into `org_permissions`, `members_permissions`, `roles_permissions`
- Add middleware helpers for the two new permission types
- Remap every org endpoint in `base.go` to the correct granular permission
- Fix all references to the removed `org:create` constant
- Update the admin role bootstrap in `create.go` to grant all permissions across all three types

**Non-Goals:**
- Changing project-level or other non-org permissions
- UI / client changes

## Decisions

### Three separate array columns on `organization_roles`
Each domain maps to its own typed column: `org_permissions org_permission[]`, `members_permissions org_members_permission[]`, `roles_permissions org_roles_permission[]`. This preserves Postgres type safety per domain.

**Alternatives considered:** A single `text[]` column — rejected (loses enum validation). A junction table — rejected (over-engineered for this scale).

### Parallel middleware helpers
Add `RequireOrgMembersPermission(perm db.OrgMembersPermission)` and `RequireOrgRolesPermission(perm db.OrgRolesPermission)` following the same pattern as `RequireOrgPermission`. They all call `checkOrgMember` internally, then fetch the role's specific permission column.

**Alternatives considered:** A single generic function with `interface{}` — rejected (loses compile-time type safety).

### `ListRoles` → `RequireOrgMembership` (no permission gate)
`org_roles_permission` has no `roles:read` value. Any org member can list roles (needed to assign roles when inviting). Only creation requires `roles:create`.

### `CreateProject` permission: `org:update`
`org:create` is removed. The closest semantic fit for "can create resources in this org" is `org:update`. This is the minimal fix to keep project creation working.

### `ListOrganizationAdminMembers` redefined as `org:update + org:delete`
Used internally to notify org admins on project creation. Admins are now defined as roles whose `org_permissions` contains both `org:update` and `org:delete`.

## Risks / Trade-offs

- **Data migration**: Existing `organization_roles` rows will have empty `members_permissions` and `roles_permissions` after the migration. An `UPDATE` in the migration promotes current admins (those with full `org_permissions`) to also hold all member/role permissions.
- **`org:statistics` not yet wired to any endpoint** → no route uses it in this change; it is available for future use.

## Migration Plan

1. Write migration `000005_granular_org_permissions.up.sql`:
   - Rename `permissions` → `org_permissions`
   - Add `members_permissions org_members_permission[] NOT NULL DEFAULT '{}'`
   - Add `roles_permissions org_roles_permission[] NOT NULL DEFAULT '{}'`
   - Backfill: set all 3 permissions arrays to full values for roles that currently have all `org_permissions`
2. Run `sqlc generate`
3. Update Go code (middleware, endpoints, schemas)
4. Rollback: `000005_granular_org_permissions.down.sql` reverses column changes
