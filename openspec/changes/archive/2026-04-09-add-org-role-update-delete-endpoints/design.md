## Context

The organization roles API currently has `POST /api/v1/organizations/{orgId}/roles` (create) and `GET /api/v1/organizations/{orgId}/roles` (list). The underlying DB layer already has `UpdateOrganizationRole` and `DeleteOrganizationRole` (soft-delete via `deleted_at`) queries. The permission system uses `middleware.RequireOrgRolesPermission` with enum values `roles_create`, `roles_update`, and `roles_delete` — all three are already defined in the DB model.

## Goals / Non-Goals

**Goals:**
- Expose update and delete operations for org roles via REST endpoints
- Enforce `roles_update` permission on PATCH and `roles_delete` permission on DELETE
- Return 404 when the role does not exist (soft-deleted or wrong org)
- Reuse the existing `OrgRoleResponse` schema for the PATCH response body

**Non-Goals:**
- Reassigning members when a role is deleted (out of scope; callers manage membership separately)
- Partial-field patching semantics — all permission arrays are replaced in full on update

## Decisions

**Reuse existing DB queries without migration**
Both `UpdateOrganizationRole` and `DeleteOrganizationRole` already exist in `internal/db/organization_roles.sql.go`. No new SQL queries or schema migrations are needed.

**Add `OrgRolePathParams` to schemas**
`PATCH` and `DELETE` both need `{orgId}` + `{roleId}` path params. A new `OrgRolePathParams` struct is the minimal change, consistent with the existing `OrgMemberPathParams` pattern.

**Permission middleware at registration**
Permissions are enforced via `middleware.RequireOrgRolesPermission(db.OrgRolesPermissionRolesUpdate/RolesDelete)` at registration in `base.go`, consistent with how create, member-update, and member-delete are handled. No in-handler permission logic needed.

**404 on missing role instead of 403**
If the role ID doesn't exist (or belongs to a different org), return 404. Leaking existence via 403 is unnecessary here since the permission check already confirms org membership.

## Risks / Trade-offs

- **Role in active use when deleted** → Callers that delete a role with active members will leave those members with a dangling `role` FK. This is acceptable for now; soft-delete preserves the row. A future cleanup task can handle reassignment.
- **Full permission-array replacement on update** → Callers must send the complete desired permission arrays; partial updates are not supported. This is simpler and matches the create contract.

## Migration Plan

No database migration required. Deploy the new endpoint files and the updated `base.go` registration atomically.
