## MODIFIED Requirements

### Requirement: User can list organization members
The system SHALL allow users with `members:read` permission to view all members of an organization.

#### Scenario: User with members:read permission lists members
- **WHEN** an authenticated user with `members:read` permission makes a GET request to `/api/v1/organizations/{orgId}/members`
- **THEN** the system returns HTTP 200 with a list of all organization members

#### Scenario: User without members:read permission is denied
- **WHEN** an authenticated user WITHOUT `members:read` permission makes a GET request to `/api/v1/organizations/{orgId}/members`
- **THEN** the system returns HTTP 403 Forbidden with message "Insufficient permissions"

#### Scenario: Unauthenticated user is denied
- **WHEN** an unauthenticated user makes a GET request to `/api/v1/organizations/{orgId}/members`
- **THEN** the system returns HTTP 401 Unauthorized
