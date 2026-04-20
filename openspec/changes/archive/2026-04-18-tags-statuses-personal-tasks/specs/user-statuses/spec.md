## ADDED Requirements

### Requirement: Authenticated user can create a personal status
An authenticated user SHALL be able to create a status scoped to themselves. The status MUST have a name. Description is optional.

#### Scenario: Successful personal status creation
- **WHEN** an authenticated user sends POST `/api/v1/users/me/statuses` with a valid name
- **THEN** a new status is created with `created_by` set to the caller and `organization` null, returned with 201

#### Scenario: Missing name is rejected
- **WHEN** the request body omits the `name` field
- **THEN** the server returns 422 Unprocessable Entity

### Requirement: User can list their personal statuses including system defaults
An authenticated user SHALL be able to retrieve system statuses plus all active personal statuses they own.

#### Scenario: Successful personal statuses listing includes system defaults
- **WHEN** an authenticated user sends GET `/api/v1/users/me/statuses`
- **THEN** the server returns 200 with system statuses (`is_default = true`) and the caller's own statuses

#### Scenario: Other users' personal statuses are not included
- **WHEN** other users have personal statuses
- **THEN** those statuses do not appear in the caller's response

### Requirement: User can update their personal status
An authenticated user SHALL be able to update the name or description of a personal status they own.

#### Scenario: Successful personal status update
- **WHEN** an authenticated user sends PATCH `/api/v1/users/me/statuses/{statusId}` with new fields
- **THEN** the status is updated and returned with 200

#### Scenario: System status cannot be updated
- **WHEN** the statusId refers to a status with `is_default = true`
- **THEN** the server returns 403 Forbidden

#### Scenario: Status owned by another user returns 404
- **WHEN** the statusId belongs to a different user
- **THEN** the server returns 404 Not Found

### Requirement: User can soft-delete their personal status
An authenticated user SHALL be able to delete a personal status they own.

#### Scenario: Successful personal status deletion
- **WHEN** an authenticated user sends DELETE `/api/v1/users/me/statuses/{statusId}`
- **THEN** the status's `deleted_at` is set and the server returns 200

#### Scenario: System status cannot be deleted
- **WHEN** the statusId refers to a status with `is_default = true`
- **THEN** the server returns 403 Forbidden
