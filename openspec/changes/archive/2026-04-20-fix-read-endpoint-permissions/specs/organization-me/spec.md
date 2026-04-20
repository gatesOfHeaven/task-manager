## MODIFIED Requirements

### Requirement: User can read their own organization profile
The system SHALL allow any organization member to view their own role and permissions within that organization, regardless of other permissions they hold.

#### Scenario: Organization member reads their own profile
- **WHEN** an authenticated user who is a member of the organization makes a GET request to `/api/v1/organizations/{orgId}/me`
- **THEN** the system returns HTTP 200 with the user's role name and all their permissions (org permissions, members permissions, roles permissions)

#### Scenario: Non-member user is denied
- **WHEN** an authenticated user who is NOT a member of the organization makes a GET request to `/api/v1/organizations/{orgId}/me`
- **THEN** the system returns HTTP 404 Not Found with message "Member not found"

#### Scenario: Unauthenticated user is denied
- **WHEN** an unauthenticated user makes a GET request to `/api/v1/organizations/{orgId}/me`
- **THEN** the system returns HTTP 401 Unauthorized
