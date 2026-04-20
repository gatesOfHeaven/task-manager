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
An authenticated org member SHALL be able to retrieve all active statuses usable within their organization: system defaults plus org-scoped statuses.

#### Scenario: Successful org statuses listing includes system defaults
- **WHEN** an authenticated org member sends GET `/api/v1/organizations/{orgId}/statuses`
- **THEN** the server returns 200 with both system statuses (`is_default = true`) and org-scoped statuses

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
An authenticated org member SHALL be able to delete an org-scoped status.

#### Scenario: Successful org status deletion
- **WHEN** an authenticated org member sends DELETE `/api/v1/organizations/{orgId}/statuses/{statusId}`
- **THEN** the status's `deleted_at` is set and the server returns 200

#### Scenario: System status cannot be deleted
- **WHEN** the statusId refers to a status with `is_default = true`
- **THEN** the server returns 403 Forbidden

### Requirement: System statuses are publicly accessible
The system SHALL expose a read-only endpoint returning the three default statuses (Opened, In Progress, Done) without requiring authentication.

#### Scenario: Anyone can retrieve system statuses
- **WHEN** any client sends GET `/api/v1/statuses`
- **THEN** the server returns 200 with only statuses where `is_default = true`
