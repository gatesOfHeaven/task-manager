## Why

Users with `project:read` and `task:read` permissions cannot access read-only endpoints for organization members, roles, and their own organization profile. This is a permission mismatch: these endpoints require `org:read`, which is a broad organization management permission, not a basic read permission. The fix allows users with project/task permissions to read the organization members and roles they need visibility into.

## What Changes

- **ListMembersEndpoint** (`GET /organizations/{orgId}/members`): Changes from requiring `org:read` to requiring `members:read`
- **ListRolesEndpoint** (`GET /organizations/{orgId}/roles`): Changes from requiring `org:read` to requiring `roles:read`
- **GetOrgMeEndpoint** (`GET /organizations/{orgId}/me`): Changes from requiring `org:read` to only requiring organization membership (no permission check for reading own data)
- Ensure sprints and tasks endpoints work correctly with project-level permissions

## Capabilities

### New Capabilities

- `granular-read-permissions`: Users with project:read + task:read can now read organization members, roles, and their own org profile via granular `members:read` and `roles:read` permissions

### Modified Capabilities

- `organization-members-list`: Requirement changes from `org:read` to `members:read`
- `organization-roles-list`: Requirement changes from `org:read` to `roles:read`
- `organization-me`: Requirement changes from `org:read` to organization membership only

## Impact

- Modified files: `internal/endpoints/base.go` (middleware registration)
- Affected APIs: 3 endpoints for organization data visibility
- Database: No schema changes (permissions already exist in database)
- Backward compatibility: Granular permissions provide more precise access control
