## ADDED Requirements

### Requirement: Get own membership info in a project
The system SHALL expose `GET /api/v1/organizations/:orgId/projects/:projectId/me` which returns the authenticated user's role name, project permissions, and task permissions within the specified project.

The endpoint SHALL require a valid JWT (via `access_token` cookie or `Authorization: Bearer` header) and SHALL verify that the caller is an active member of the project.

The response body SHALL have the shape:
```json
{
  "role": "<role name>",
  "permissions": ["<project permission>", ...],
  "task_permissions": ["<task permission>", ...]
}
```

#### Scenario: Authenticated member retrieves their role and permissions
- **WHEN** a request is made to `GET /api/v1/organizations/:orgId/projects/:projectId/me` with a valid access token for a user who is an active member of the project
- **THEN** the system returns HTTP 200 with `{ role: "<role name>", permissions: [...], task_permissions: [...] }`

#### Scenario: Unauthenticated request is rejected
- **WHEN** a request is made to `GET /api/v1/organizations/:orgId/projects/:projectId/me` without an access token
- **THEN** the system returns HTTP 401

#### Scenario: Expired token is rejected
- **WHEN** a request is made with an expired access token
- **THEN** the system returns HTTP 403

#### Scenario: Non-member is rejected
- **WHEN** a valid token belongs to a user who is not a member of the specified project
- **THEN** the system returns HTTP 403

#### Scenario: Invalid project ID is rejected
- **WHEN** the `:projectId` path parameter is not a valid UUID
- **THEN** the system returns HTTP 400

#### Scenario: Invalid org ID is rejected
- **WHEN** the `:orgId` path parameter is not a valid UUID
- **THEN** the system returns HTTP 400

#### Scenario: Project does not exist
- **WHEN** the `:projectId` is a valid UUID but no project with that ID exists
- **THEN** the system returns HTTP 404
