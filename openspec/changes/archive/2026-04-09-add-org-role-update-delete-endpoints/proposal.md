## Why

The organization roles API currently only supports creating and listing roles, leaving no way for authorized members to update or remove roles. This gap means role management is incomplete and any misconfigured role must be worked around rather than corrected.

## What Changes

- Add `PATCH /api/v1/organizations/{orgId}/roles/{roleId}` to update a role's name and permissions
- Add `DELETE /api/v1/organizations/{orgId}/roles/{roleId}` to soft-delete a role
- Both endpoints enforce permission checks: `roles_update` and `roles_delete` respectively (using the existing `OrgRolesPermission` enum values)
- Add `OrgRolePathParams` schema struct (with `orgId` + `roleId` path params)
- Register both endpoints in `internal/endpoints/base.go` with `middleware.RequireOrgRolesPermission`

## Capabilities

### New Capabilities
- `org-role-update`: PATCH endpoint to update an organization role's name and permission sets, gated on `roles_update` permission
- `org-role-delete`: DELETE endpoint to soft-delete an organization role, gated on `roles_delete` permission

### Modified Capabilities

## Impact

- New files: `internal/endpoints/organizations/roles/update.go`, `internal/endpoints/organizations/roles/delete.go`
- Modified files: `internal/resources/schemas/organization.go` (add `OrgRolePathParams`), `internal/endpoints/base.go` (register new endpoints)
- Existing DB queries `UpdateOrganizationRole` and `DeleteOrganizationRole` in `internal/db/organization_roles.sql.go` are already available — no schema migrations needed
