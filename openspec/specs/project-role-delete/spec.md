# project-role-delete Specification

## Purpose
TBD - created by archiving change role-edit-delete-endpoints. Update Purpose after archive.
## Requirements
### Requirement: Authorized member can delete a project role
The system SHALL provide `DELETE /api/v1/organizations/{orgId}/projects/{projectId}/roles/{roleId}` to soft-delete a project role. The caller MUST hold the `project:manage_roles` project permission. The role record is retained with `deleted_at` set (soft delete).

#### Scenario: Successful role deletion
- **WHEN** an authenticated member with `project:manage_roles` permission sends DELETE with a valid `orgId`, `projectId`, and `roleId`
- **THEN** the system soft-deletes the role and returns `200 OK` with the deleted `ProjectRoleResponse`

#### Scenario: Role not found
- **WHEN** an authenticated member with `project:manage_roles` permission sends DELETE with a `roleId` that does not exist or is already soft-deleted
- **THEN** the system returns `404 Not Found`

#### Scenario: Invalid role ID format
- **WHEN** the `roleId` path param is not a valid UUID
- **THEN** the system returns `400 Bad Request`

#### Scenario: Caller lacks project:manage_roles permission
- **WHEN** an authenticated member without `project:manage_roles` permission sends DELETE
- **THEN** the system returns `403 Forbidden`

#### Scenario: Unauthenticated request
- **WHEN** no valid access token is provided
- **THEN** the system returns `401 Unauthorized`

