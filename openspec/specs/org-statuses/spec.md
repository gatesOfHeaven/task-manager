## ADDED Requirements

### Requirement: Org member can create a custom status for their organization
An authenticated org member SHALL be able to create a status scoped to their organization. The status MUST have a name. Description is optional. The created status is visible to all members of the organization.

#### Scenario: Successful org status creation
- **WHEN** an authenticated org member sends POST `/api/v1/organizations/{orgId}/statuses` with a valid name
- **THEN** a new status is created with `organization` set to the orgId and `created_by` set to the caller, returned with 201

#### Scenario: Missing name is rejected
- **WHEN** the request body omits the `name` field
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Non-member cannot create org status
- **WHEN** a user who is not a member of the organization sends the request
- **THEN** the server returns 403 Forbidden

### Requirement: Org member can list statuses for their organization
An authenticated org member SHALL be able to retrieve all statuses visible to their organization, determined by the `status_preferences` table. Only statuses with a preference row for this org are returned, ordered by `position` ascending. System statuses with no preference row are excluded.

#### Scenario: Successful org statuses listing reflects preferences
- **WHEN** an authenticated org member sends GET `/api/v1/organizations/{orgId}/statuses`
- **THEN** the server returns 200 with statuses that have preference rows for this org, ordered by `position` ascending

#### Scenario: Hidden system status is excluded
- **WHEN** a system status has no preference row for the org
- **THEN** that system status does not appear in the response

#### Scenario: Deleted statuses are excluded
- **WHEN** some org statuses have `deleted_at` set
- **THEN** those statuses are not included in the response

### Requirement: Org status can be updated
An authenticated org member SHALL be able to update the name or description of an org-scoped status.

#### Scenario: Successful org status update
- **WHEN** an authenticated org member sends PATCH `/api/v1/organizations/{orgId}/statuses/{statusId}` with new fields
- **THEN** the status is updated and returned with 200

#### Scenario: System status cannot be updated
- **WHEN** the statusId refers to a status with `is_default = true`
- **THEN** the server returns 403 Forbidden

#### Scenario: Status from different org returns 404
- **WHEN** the statusId belongs to a different organization
- **THEN** the server returns 404 Not Found

### Requirement: Org status can be soft-deleted
An authenticated org member SHALL be able to delete an org-scoped status. Deleting an org-owned status soft-deletes it in the `statuses` table, which cascades to remove its preference row.

#### Scenario: Successful org status deletion
- **WHEN** an authenticated org member sends DELETE `/api/v1/organizations/{orgId}/statuses/{statusId}` for an org-owned status
- **THEN** the status's `deleted_at` is set, its preference row is removed by cascade, and the server returns 200

#### Scenario: System status is hidden for the org instead of rejected
- **WHEN** an authenticated org member with `org:manage_status` sends DELETE for a system status (`is_default = true`)
- **THEN** the system status's preference row is deleted (hiding it for this org), the global status is unchanged, and the server returns 200

#### Scenario: Already-hidden system status delete is a no-op
- **WHEN** the org member attempts to delete a system status that has no preference row for their org
- **THEN** the server returns 404 Not Found

### Requirement: System statuses are publicly accessible
The system SHALL expose a read-only endpoint returning the three default statuses (Opened, In Progress, Done) without requiring authentication.

#### Scenario: Anyone can retrieve system statuses
- **WHEN** any client sends GET `/api/v1/statuses`
- **THEN** the server returns 200 with only statuses where `is_default = true`
