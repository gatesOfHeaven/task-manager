## ADDED Requirements

### Requirement: Get own membership info in an organization
The system SHALL expose `GET /api/v1/organizations/:orgId/me` which returns the authenticated user's role name and permissions within the specified organization.

The endpoint SHALL require a valid JWT (via `access_token` cookie or `Authorization: Bearer` header) and SHALL verify that the caller is an active member of the organization.

The response body SHALL have the shape:
```json
{
  "role": "<role name>",
  "permissions": ["<permission>", ...]
}
```

#### Scenario: Authenticated member retrieves their role and permissions
- **WHEN** a request is made to `GET /api/v1/organizations/:orgId/me` with a valid access token for a user who is an active member of the org
- **THEN** the system returns HTTP 200 with `{ role: "<role name>", permissions: [...] }`

#### Scenario: Unauthenticated request is rejected
- **WHEN** a request is made to `GET /api/v1/organizations/:orgId/me` without an access token
- **THEN** the system returns HTTP 401

#### Scenario: Expired token is rejected
- **WHEN** a request is made with an expired access token
- **THEN** the system returns HTTP 403

#### Scenario: Non-member is rejected
- **WHEN** a valid token belongs to a user who is not a member of the specified organization
- **THEN** the system returns HTTP 403

#### Scenario: Invalid org ID is rejected
- **WHEN** the `:orgId` path parameter is not a valid UUID
- **THEN** the system returns HTTP 400

#### Scenario: Org does not exist
- **WHEN** the `:orgId` is a valid UUID but no organization with that ID exists
- **THEN** the system returns HTTP 403 (membership check fails)
