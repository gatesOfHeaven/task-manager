## ADDED Requirements

### Requirement: Authorized member can delete an organization role
The system SHALL provide `DELETE /api/v1/organizations/{orgId}/roles/{roleId}` to soft-delete a role. The caller MUST hold the `roles_delete` org-roles permission. The role record is retained with `deleted_at` set (soft delete).

#### Scenario: Successful role deletion
- **WHEN** an authenticated member with `roles_delete` permission sends DELETE with a valid `orgId` and `roleId`
- **THEN** the system soft-deletes the role and returns `200 OK` with the deleted `OrgRoleResponse`

#### Scenario: Role not found
- **WHEN** an authenticated member with `roles_delete` permission sends DELETE with a `roleId` that does not exist or is already soft-deleted
- **THEN** the system returns `404 Not Found`

#### Scenario: Invalid role ID format
- **WHEN** the `roleId` path param is not a valid UUID
- **THEN** the system returns `400 Bad Request`

#### Scenario: Caller lacks roles_delete permission
- **WHEN** an authenticated member without `roles_delete` permission sends DELETE
- **THEN** the system returns `403 Forbidden`

#### Scenario: Unauthenticated request
- **WHEN** no valid access token is provided
- **THEN** the system returns `401 Unauthorized`
