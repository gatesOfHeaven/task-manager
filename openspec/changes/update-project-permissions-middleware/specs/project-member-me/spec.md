## MODIFIED Requirements

### Requirement: Get own membership info in a project
The system SHALL expose `GET /api/v1/organizations/:orgId/projects/:projectId/me` which returns the authenticated user's role name, project permissions, and task permissions within the specified project.

The endpoint SHALL require a valid JWT (via `access_token` cookie or `Authorization: Bearer` header) and SHALL verify that the caller is an active member of the **organization** (not a specific project permission).

The response body SHALL have the shape:
```json
{
  "role": "<role name>",
  "permissions": ["<project permission>", ...],
  "task_permissions": ["<task permission>", ...]
}
```

Project member write operations (create, update, delete member) SHALL require `project:manage_members` permission.

Project role write operations (create role) SHALL require `project:manage_roles` permission.

Project role read operations (list roles) SHALL be accessible to users with either `project:read` OR `project:manage_roles` permission.

#### Scenario: Authenticated member retrieves their role and permissions
- **WHEN** a request is made to `GET /api/v1/organizations/:orgId/projects/:projectId/me` with a valid access token for a user who is an active member of the project
- **THEN** the system returns HTTP 200 with `{ role: "<role name>", permissions: [...], task_permissions: [...] }`

#### Scenario: Unauthenticated request is rejected
- **WHEN** a request is made to `GET /api/v1/organizations/:orgId/projects/:projectId/me` without an access token
- **THEN** the system returns HTTP 401

#### Scenario: Non-member is rejected
- **WHEN** a valid token belongs to a user who is not a member of the specified project
- **THEN** the system returns HTTP 403

#### Scenario: User with project:manage_members can manage project members
- **WHEN** a user with `project:manage_members` permission creates, updates, or deletes a project member
- **THEN** the system returns HTTP 200 or 201

#### Scenario: User without project:manage_members cannot manage project members
- **WHEN** a user with only `project:update` (but not `project:manage_members`) attempts a member write operation
- **THEN** the system returns HTTP 403

#### Scenario: User with project:manage_roles can create project roles
- **WHEN** a user with `project:manage_roles` creates a project role
- **THEN** the system returns HTTP 201

#### Scenario: User with project:read can list project roles
- **WHEN** a user with `project:read` requests the list of project roles
- **THEN** the system returns HTTP 200

#### Scenario: User with project:manage_roles can list project roles
- **WHEN** a user with `project:manage_roles` requests the list of project roles
- **THEN** the system returns HTTP 200

#### Scenario: User with only project:update cannot list project roles
- **WHEN** a user with only `project:update` (but neither `project:read` nor `project:manage_roles`) requests the list of project roles
- **THEN** the system returns HTTP 403
