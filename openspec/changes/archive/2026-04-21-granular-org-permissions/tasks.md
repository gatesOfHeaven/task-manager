## 1. Schema & Migration

- [x] 1.1 Update `.sql/schema.sql`: rename `organization_roles.permissions` → `org_permissions`; add `members_permissions org_members_permission[] NOT NULL DEFAULT '{}'` and `roles_permissions org_roles_permission[] NOT NULL DEFAULT '{}'`
- [x] 1.2 Create `.sql/migrations/000005_granular_org_permissions.up.sql`: `ALTER TABLE organization_roles RENAME COLUMN permissions TO org_permissions`, add the two new columns, backfill full permissions for existing all-permission roles
- [x] 1.3 Create `.sql/migrations/000005_granular_org_permissions.down.sql`: reverse the column changes

## 2. SQL Queries

- [x] 2.1 Update `CreateOrganizationRole` in `.sql/queries/organization_roles.sql` to insert into `org_permissions`, `members_permissions`, `roles_permissions`
- [x] 2.2 Update `UpdateOrganizationRole` query to update all 3 permission columns
- [x] 2.3 Update `ListOrganizationAdminMembers` in `.sql/queries/organization_members.sql` to check `org_permissions @> array['org:update','org:delete']::org_permission[]` (remove reference to removed `org:create`)
- [x] 2.4 Run `sqlc generate` to regenerate `internal/db/`

## 3. Response & Request Schemas

- [x] 3.1 Update `CreateOrgRoleBody` in `internal/resources/schemas/organization.go`: replace `Permissions []string` with `OrgPermissions []string`, `MembersPermissions []string`, `RolesPermissions []string`
- [x] 3.2 Update `OrgRoleResponse`: replace `Permissions []db.OrgPermission` with `OrgPermissions []db.OrgPermission`, `MembersPermissions []db.OrgMembersPermission`, `RolesPermissions []db.OrgRolesPermission`

## 4. Middleware

- [x] 4.1 Add `RequireOrgMembersPermission(perm db.OrgMembersPermission)` to `pkg/middleware/org_permission.go` — same pattern as `RequireOrgPermission` but checks `role.MembersPermissions`
- [x] 4.2 Add `RequireOrgRolesPermission(perm db.OrgRolesPermission)` to `pkg/middleware/org_permission.go`

## 5. Endpoint: Create Org (admin role bootstrap)

- [x] 5.1 Update `internal/endpoints/organizations/create.go`: pass all 3 permission arrays when creating the admin role via `CreateOrganizationRole`

## 6. Endpoint: Create & Update Role

- [x] 6.1 Update `internal/endpoints/organizations/roles/create.go`: parse `OrgPermissions`, `MembersPermissions`, `RolesPermissions` from request body and pass to `CreateOrganizationRole`

## 7. Permissions List Endpoint

- [x] 7.1 Update `internal/endpoints/permissions/org.go`: expose all three permission type lists in the response (or update return type to a struct with 3 slices)

## 8. Route Registration

- [x] 8.1 Update `internal/endpoints/base.go` — org endpoints:
  - `SendInvite` → `RequireOrgMembersPermission(db.OrgMembersPermissionMembersInvite)`
  - `CreateMember` → `RequireOrgMembersPermission(db.OrgMembersPermissionMembersInvite)`
  - `UpdateMember` → `RequireOrgMembersPermission(db.OrgMembersPermissionMembersUpdate)`
  - `DeleteMember` → `RequireOrgMembersPermission(db.OrgMembersPermissionMembersDelete)`
  - `ListRoles` → `RequireOrgMembership` (remove old `RequireAnyOrgPermission`)
  - `CreateRole` → `RequireOrgRolesPermission(db.OrgRolesPermissionRolesCreate)`
  - `CreateProject` → `RequireOrgPermission(db.OrgPermissionOrgUpdate)` (replace removed `OrgPermissionOrgCreate`)
