## MODIFIED Requirements

### Requirement: User can list organization roles
The system SHALL allow users with `roles:read` permission to view all roles defined in an organization.

#### Scenario: User with roles:read permission lists roles
- **WHEN** an authenticated user with `roles:read` permission makes a GET request to `/api/v1/organizations/{orgId}/roles`
- **THEN** the system returns HTTP 200 with a list of all organization roles including their permissions

#### Scenario: User without roles:read permission is denied
- **WHEN** an authenticated user WITHOUT `roles:read` permission makes a GET request to `/api/v1/organizations/{orgId}/roles`
- **THEN** the system returns HTTP 403 Forbidden with message "Insufficient permissions"

#### Scenario: Unauthenticated user is denied
- **WHEN** an unauthenticated user makes a GET request to `/api/v1/organizations/{orgId}/roles`
- **THEN** the system returns HTTP 401 Unauthorized
