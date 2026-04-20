## ADDED Requirements

### Requirement: Authorized member can update an organization role
The system SHALL provide `PATCH /api/v1/organizations/{orgId}/roles/{roleId}` to update a role's name and permission sets. The caller MUST hold the `roles_update` org-roles permission. All permission arrays are replaced in full.

#### Scenario: Successful role update
- **WHEN** an authenticated member with `roles_update` permission sends PATCH with a valid `orgId`, `roleId`, and a body containing `name` and permission arrays
- **THEN** the system updates the role and returns `200 OK` with the updated `OrgRoleResponse`

#### Scenario: Role not found
- **WHEN** an authenticated member with `roles_update` permission sends PATCH with a `roleId` that does not exist or is soft-deleted
- **THEN** the system returns `404 Not Found`

#### Scenario: Invalid role ID format
- **WHEN** the `roleId` path param is not a valid UUID
- **THEN** the system returns `400 Bad Request`

#### Scenario: Caller lacks roles_update permission
- **WHEN** an authenticated member without `roles_update` permission sends PATCH
- **THEN** the system returns `403 Forbidden`

#### Scenario: Unauthenticated request
- **WHEN** no valid access token is provided
- **THEN** the system returns `401 Unauthorized`
