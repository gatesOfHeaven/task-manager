## ADDED Requirements

### Requirement: Create org-scoped status
An org member SHALL be able to create a status scoped to their organization. The status MUST have a name. The `created_by` field is set to the authenticated user.

#### Scenario: Successful org status creation
- **WHEN** `POST /api/v1/organizations/{orgId}/statuses` is called by an org member with a valid name
- **THEN** the system creates and returns the status with HTTP 201, with `organization` set and `user_id` null

#### Scenario: Caller not an org member
- **WHEN** the authenticated user is not a member of the org
- **THEN** the system returns HTTP 403

### Requirement: Create user-scoped status
An authenticated user SHALL be able to create a personal status not tied to any org.

#### Scenario: Successful personal status creation
- **WHEN** `POST /api/v1/statuses` is called by an authenticated user with a valid name
- **THEN** the system creates and returns the status with HTTP 201, with `user_id` set and `organization` null

### Requirement: List org statuses
An org member SHALL be able to list all statuses for an organization.

#### Scenario: Successful list
- **WHEN** `GET /api/v1/organizations/{orgId}/statuses` is called by an org member
- **THEN** the system returns all non-deleted org statuses ordered by created_at ascending

### Requirement: List user's personal statuses
An authenticated user SHALL be able to list their own user-scoped statuses.

#### Scenario: Successful list
- **WHEN** `GET /api/v1/statuses` is called by an authenticated user
- **THEN** the system returns all non-deleted statuses where `user_id = caller`

### Requirement: Get status by ID
Any authenticated user SHALL be able to retrieve a status by ID, provided they are the owner (creator of a user-scoped status or a member of the owning org).

#### Scenario: Status found and caller is authorized
- **WHEN** `GET /api/v1/statuses/{statusId}` is called by the owning user or an org member
- **THEN** the system returns the status with HTTP 200

#### Scenario: Caller not authorized
- **WHEN** the status belongs to a different user or org the caller isn't a member of
- **THEN** the system returns HTTP 403

### Requirement: Update status
The owner of a status SHALL be able to update its name and description.

#### Scenario: Successful update
- **WHEN** `PUT /api/v1/statuses/{statusId}` is called by the authorized owner with valid fields
- **THEN** the system updates and returns the status with HTTP 200

### Requirement: Delete status
The owner of a status SHALL be able to soft-delete it.

#### Scenario: Successful deletion
- **WHEN** `DELETE /api/v1/statuses/{statusId}` is called by the authorized owner
- **THEN** the system sets `deleted_at` and returns HTTP 200

#### Scenario: Status in use
- **WHEN** a task references this status (and `on delete restrict` is in effect)
- **THEN** the system returns HTTP 409 (conflict)
