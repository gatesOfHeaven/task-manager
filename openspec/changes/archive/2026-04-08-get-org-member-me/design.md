## Context

The project uses a fasthttp-based router with a typed `httplib.Request` / `httplib.Response` pattern. Auth is handled via `RequireAuth` middleware that reads an `access_token` HttpOnly cookie (or `Authorization: Bearer` header), verifies the JWT, and stores an `*authlib.AuthUser` (containing `ID` and `Email`) in the request context under the key `"auth_user"`. Organization membership is enforced by `RequireOrgMembership` middleware.

The `organization_members` table references `organization_roles`, which holds `name` and `permissions (org_permission[])`. A `GetOrganizationMember` query already exists but returns only the member row (no role details). The `ListOrganizationMembersWithUsersAndRoles` query shows the join pattern needed.

## Goals / Non-Goals

**Goals:**
- Expose `GET /api/v1/organizations/:orgId/me` that returns the caller's `role` (name) and `permissions` within the org
- Reuse existing auth middleware (`RequireAuth` + `RequireOrgMembership`) — no new auth logic
- Add a focused SQLC query that fetches role name + permissions for a single (org, user) pair

**Non-Goals:**
- Returning full member metadata (status, created_at, etc.) — callers only need role + permissions
- Modifying any existing queries or endpoints

## Decisions

### Use `RequireOrgMembership` middleware
The same middleware already used by `GetOrg` and `ListMembers` enforces that the caller is an active member of the org. Using it here means no 403/membership check logic in the handler itself.

**Alternatives considered:** Custom permission check in handler — rejected, duplicates middleware logic.

### Add a new SQLC query `GetOrganizationMemberWithRole`
Joins `organization_members` with `organization_roles` for a given `(organization, user)` pair to return `role_name` and `permissions` in a single DB round-trip.

**Alternatives considered:** Two queries (fetch member, then fetch role by ID) — rejected, unnecessary extra round-trip.

### Response shape: `{ role: string, permissions: []string }`
Minimal surface: callers need role name for display and permissions for access control decisions. UUIDs are not useful on the client side here.

**Alternatives considered:** Returning full `OrgMemberResponse` — rejected, over-fetches data not needed by this endpoint.

## Risks / Trade-offs

- **Stale permissions in cached clients** → Mitigation: no caching is applied; each request hits the DB.
- **`RequireOrgMembership` queries the DB independently** → results in two DB queries per request (middleware + handler). Acceptable for now; future optimization could thread the member row through context.

## Migration Plan

- No schema changes; no data migration needed.
- New SQL query added to `.sql/queries/organization_members.sql` and regenerated via SQLC.
- New endpoint file registered in `internal/endpoints/base.go`.
- Deploy is a simple roll-forward; rollback removes the route registration.
