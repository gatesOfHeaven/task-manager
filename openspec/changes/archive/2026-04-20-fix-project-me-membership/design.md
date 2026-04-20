## Context

`GET /projects/:orgId/:projectId/me` returns the caller's project membership info (role, permissions, task_permissions). It is currently gated behind `ProjectPermissionMiddleware(project:read)`, which checks that the caller's role includes the `project:read` permission. This is inconsistent with the intent: the endpoint only reads the caller's own membership record — no project-wide data is exposed.

The org-level equivalent (`GET /organizations/:orgId/me`) was already fixed: it uses a bare `OrganizationMembershipMiddleware()` that only verifies membership, not any specific permission.

## Goals / Non-Goals

**Goals:**
- Any authenticated project member can call `/projects/:id/me`, regardless of their role's permissions
- Middleware still loads project context (member, role, project, org) into the request via `httplib.Provide` — endpoint handler is unchanged

**Non-Goals:**
- No changes to what the endpoint returns
- No changes to other project endpoints
- No new permissions or DB schema changes

## Decisions

**Add `ProjectMembershipMiddleware()` rather than reusing `ProjectPermissionMiddleware` with a weaker check.**

`ProjectPermissionMiddleware` is parameterised on a permission and always does `slices.Contains(permissions, permission)`. A separate `ProjectMembershipMiddleware` skips that check entirely, matching the pattern already used for `OrganizationMembershipMiddleware()`. This keeps permission semantics clean — a "membership" middleware has no permission arg, making its intent obvious at the call site.

## Risks / Trade-offs

- **No real risk**: the endpoint only exposes the caller's own role/permissions. No other member's data is returned.
- **Consistency gain**: aligns project and org "me" endpoints to the same pattern.
