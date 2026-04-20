## Context

The project already has per-project permission middleware (`pkg/middleware/project_permission.go`) that resolves a caller's project role via `GetProjectMember` + `GetProjectRoleByID`. The org layer has a dedicated `GET /organizations/{orgId}/me` endpoint (served by `GetOrgMeEndpoint`) that exposes the same information to clients without them needing elevated access. The project layer lacks an equivalent self-service endpoint; clients currently have no way to discover their own permissions short of listing all members.

## Goals / Non-Goals

**Goals:**
- Add `GET /api/v1/organizations/{orgId}/projects/{projectId}/me` returning the caller's role name, project permissions, and task permissions.
- Reuse existing DB queries (`GetProjectMember`, `GetProjectRoleByID`) — no new SQL or migrations.
- Follow the exact same handler style as `GetOrgMeEndpoint`.

**Non-Goals:**
- Adding a combined `GetProjectMemberWithRole` SQL query (not required; two cheap PK lookups are fine for this read path).
- Exposing other members' permissions.
- Any write operations.

## Decisions

**Reuse existing two-query pattern instead of adding a new JOIN query**
The org endpoint added a dedicated `GetOrganizationMemberWithRole` JOIN query. For the project endpoint, the member lookup (`GetProjectMember`) and role lookup (`GetProjectRoleByID`) are already available and used in middleware. Introducing a third query file and SQL just for this endpoint adds maintenance surface. Two sequential PK lookups are negligible overhead.

**Return both `permissions` (project) and `task_permissions` in response**
`ProjectRole` carries both `Permissions []ProjectPermission` and `TaskPermissions []TaskPermission`. Returning both mirrors what the middleware already uses and gives clients the full picture in one call.

**Use `ProjectPathParams` (already has `orgId` + `projectId`)**
No new path-param schema needed.

**Auth guard: require authenticated user, verify membership**
Same as org `/me`: return 401 if no auth token, 400 for invalid UUIDs, 403 if not a project member.

## Risks / Trade-offs

- [Two queries instead of one] → Acceptable: both are indexed PK lookups. If latency becomes a concern, a JOIN query can be added later without changing the API contract.
- [orgId is accepted in path but not used to scope the member lookup] → The member is scoped to `projectId`; `orgId` is structural/routing only (same as the existing project endpoints). This is consistent with the rest of the project routes.

## Migration Plan

1. Add `ProjectMemberMeResponse` struct to `internal/resources/schemas/project.go`.
2. Create `internal/endpoints/projects/me.go` with `GetProjectMeEndpoint`.
3. Register the endpoint in the router alongside other project routes.
4. No DB migrations or feature flags required.
5. Rollback: remove the handler file and deregister the route.
