## Why

Clients need to know the current user's role and permissions within a specific organization to drive UI access control decisions. Currently there is no endpoint that returns this information scoped to both the authenticated user and a given organization.

## What Changes

- Add `GET /api/v1/organizations/:orgId/me` endpoint
- Extract user identity from the JWT stored in the auth cookie
- Query `organization_members` table to retrieve the user's `role` and `permissions` for the given org
- Return `{ role, permissions }` in the response body

## Capabilities

### New Capabilities

- `org-member-me`: Returns the authenticated user's role and permissions within a specific organization

### Modified Capabilities

<!-- No existing specs are changing requirements -->

## Impact

- New route registered in the organizations router
- Reads from `organization_members` table (no writes)
- Depends on existing cookie-based JWT auth middleware
- No schema changes required
