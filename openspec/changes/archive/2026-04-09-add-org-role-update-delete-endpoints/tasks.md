## 1. Schema

- [x] 1.1 Add `OrgRolePathParams` struct to `internal/resources/schemas/organization.go` with `OrgID` and `RoleID` path params

## 2. Update Endpoint

- [x] 2.1 Create `internal/endpoints/organizations/roles/update.go` with `UpdateRoleEndpoint` (PATCH method, path `/api/v1/organizations/{orgId}/roles/{roleId}`)
- [x] 2.2 Parse `orgId` and `roleId` UUIDs; return 400 on invalid format
- [x] 2.3 Call `db.UpdateOrganizationRole` with name and permission arrays from request body; return 404 if no rows updated, 500 on other errors
- [x] 2.4 Return `200 OK` with updated `OrgRoleResponse`

## 3. Delete Endpoint

- [x] 3.1 Create `internal/endpoints/organizations/roles/delete.go` with `DeleteRoleEndpoint` (DELETE method, path `/api/v1/organizations/{orgId}/roles/{roleId}`)
- [x] 3.2 Parse `orgId` and `roleId` UUIDs; return 400 on invalid format
- [x] 3.3 Call `db.DeleteOrganizationRole`; return 404 if no rows returned, 500 on other errors
- [x] 3.4 Return `200 OK` with deleted `OrgRoleResponse`

## 4. Route Registration

- [x] 4.1 Register `UpdateRoleEndpoint` in `internal/endpoints/base.go` with `middleware.RequireAuth` and `middleware.RequireOrgRolesPermission(db.OrgRolesPermissionRolesUpdate)`
- [x] 4.2 Register `DeleteRoleEndpoint` in `internal/endpoints/base.go` with `middleware.RequireAuth` and `middleware.RequireOrgRolesPermission(db.OrgRolesPermissionRolesDelete)`
