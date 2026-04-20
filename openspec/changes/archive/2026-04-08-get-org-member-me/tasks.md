## 1. Database Query

- [x] 1.1 Add `GetOrganizationMemberWithRole` SQL query to `.sql/queries/organization_members.sql` — joins `organization_members` with `organization_roles` on `(organization, user)` returning `role_name` and `permissions`
- [x] 1.2 Run SQLC code generation to produce the Go query method in `internal/db/`

## 2. Response Schema

- [x] 2.1 Add `OrgMemberMeResponse` struct to `internal/resources/schemas/organization.go` with fields `Role string` and `Permissions []db.OrgPermission`

## 3. Endpoint Implementation

- [x] 3.1 Create `internal/endpoints/organizations/me.go` with `GetOrgMeEndpoint` struct
- [x] 3.2 Implement `GetPath()` → `/api/v1/organizations/{orgId}/me`, `GetMethod()` → `GET`, `GetSummary()`
- [x] 3.3 In `Handle`: extract `authUser` from `req.Ctx.UserValue("auth_user")`, parse `orgId` path param as UUID
- [x] 3.4 Call `GetOrganizationMemberWithRole(ctx, {Organization: orgID, User: userID})` and map result to `OrgMemberMeResponse`
- [x] 3.5 Return HTTP 200 with role name and permissions; return HTTP 400 on invalid UUID, HTTP 404 if member not found

## 4. Route Registration

- [x] 4.1 Register `GetOrgMeEndpoint{}` in `internal/endpoints/base.go` under Organizations section using `RegisterProtectedEndpoint` with `middleware.RequireAuth` and `middleware.RequireOrgMembership`
