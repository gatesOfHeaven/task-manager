## Context

Currently, three read-only endpoints require `org:read` permission:
1. `GET /organizations/{orgId}/members` — requires `OrgPermissionOrgRead`
2. `GET /organizations/{orgId}/roles` — requires `OrgPermissionOrgRead`
3. `GET /organizations/{orgId}/me` — requires `OrgPermissionOrgRead`

`org:read` is a broad organization-level permission intended for reading organization settings. However, users who are organization members with only `project:read` and `task:read` permissions cannot access basic organizational data (members, roles, their own profile) they need visibility into.

The permission system already has granular permission types for this use case:
- `OrgMembersPermissionMembersRead` ("members:read") — already defined, just not wired to the endpoint
- `OrgRolesPermissionRolesRead` ("roles:read") — already defined, just not wired to the endpoint

## Goals / Non-Goals

**Goals:**
- Allow users with `project:read` + `task:read` to read organization members list
- Allow users with `project:read` + `task:read` to read organization roles list
- Allow users with `project:read` + `task:read` to read their own organization profile (/me)
- Use existing granular permission types without adding new ones
- Fix without database schema changes or data migrations

**Non-Goals:**
- Changing permissions for write/delete/manage operations
- Modifying project or task permission requirements
- Adding new permission types

## Decisions

**Decision 1: Use existing granular permissions**
- Rationale: `members:read` and `roles:read` permissions already exist in the database schema. Reusing them avoids schema changes and aligns with the existing permission hierarchy.
- Alternative considered: Create new permissions like `project:read-org-info` — rejected because `members:read` and `roles:read` already exist and are semantically correct.

**Decision 2: Remove permission check for `/me` endpoint**
- The `/me` endpoint returns the current user's own role and permissions. This is informational and should not require a special permission.
- Rationale: Users need to know their own permissions for UI/UX purposes. The organizationMembershipMiddleware already verifies they're a member, which is sufficient.
- Alternative considered: Create a new `org:read-me` permission — rejected as unnecessary; organization membership check is the correct boundary.

**Decision 3: Modify only middleware registration in base.go**
- Change three middleware registrations from `OrganizationPermissionMiddleware(db.OrgPermissionOrgRead)` to use granular permissions or just membership check
- No endpoint code changes needed (endpoints are already permission-agnostic, middleware enforces policy)
- Rationale: Aligns with architecture where middleware handles permission policy, endpoints handle logic

**Decision 4: Verify sprints and tasks endpoints work correctly**
- ProjectContext query checks both membership and permission
- Ensure ProjectPermissionMiddleware with `project:read` doesn't have hidden dependency on org-level permissions
- Rationale: Confirm the fix is complete for the reported issue

## Risks / Trade-offs

**Risk: Users might have outdated roles cached client-side**
- Mitigation: `/me` endpoint already fetches current role from database on each call; no stale data issue

**Risk: Existing admin/viewer roles might not grant `members:read` or `roles:read`**
- Mitigation: Default roles created during organization creation should include these read permissions. If they don't, it's a separate issue in role creation logic (not in scope for this fix)
- Verification step: Check existing default role seeds to confirm they have these permissions

**Trade-off: `members:read` and `roles:read` are more granular than needed for some use cases**
- Accepted: Granularity is a feature; allows fine-grained permission models in future
