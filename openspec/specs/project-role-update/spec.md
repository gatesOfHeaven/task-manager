# project-role-update Specification

## Purpose
TBD - created by archiving change role-edit-delete-endpoints. Update Purpose after archive.
## Requirements
### Requirement: Authorized member can update a project role
The system SHALL provide `PATCH /api/v1/organizations/{orgId}/projects/{projectId}/roles/{roleId}` to update a role's `name`, `permissions`, and `task_permissions`. The caller MUST hold the `project:manage_roles` project permission. All permission arrays are replaced in full.

#### Scenario: Successful role update
- **WHEN** an authenticated member with `project:manage_roles` permission sends PATCH with a valid `orgId`, `projectId`, `roleId`, and a body containing `name`, `permissions`, and `task_permissions`
- **THEN** the system updates the role and returns `200 OK` with the updated `ProjectRoleResponse`

#### Scenario: Role not found
- **WHEN** an authenticated member with `project:manage_roles` permission sends PATCH with a `roleId` that does not exist or is soft-deleted
- **THEN** the system returns `404 Not Found`

#### Scenario: Invalid role ID format
- **WHEN** the `roleId` path param is not a valid UUID
- **THEN** the system returns `400 Bad Request`

#### Scenario: Caller lacks project:manage_roles permission
- **WHEN** an authenticated member without `project:manage_roles` permission sends PATCH
- **THEN** the system returns `403 Forbidden`

#### Scenario: Unauthenticated request
- **WHEN** no valid access token is provided
- **THEN** the system returns `401 Unauthorized`

