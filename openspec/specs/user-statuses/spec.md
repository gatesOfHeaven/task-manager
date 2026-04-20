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
An authenticated user SHALL be able to retrieve statuses visible to them, determined by the `status_preferences` table. Only statuses with a preference row for this user are returned, ordered by `position` ascending. System statuses with no preference row are excluded.

#### Scenario: Successful personal statuses listing reflects preferences
- **WHEN** an authenticated user sends GET `/api/v1/users/me/statuses`
- **THEN** the server returns 200 with statuses that have preference rows for this user, ordered by `position` ascending

#### Scenario: Hidden system status is excluded
- **WHEN** a system status has no preference row for the user
- **THEN** that system status does not appear in the response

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
An authenticated user SHALL be able to delete a personal status they own. Deleting a personal status soft-deletes it in the `statuses` table, which cascades to remove its preference row.

#### Scenario: Successful personal status deletion
- **WHEN** an authenticated user sends DELETE `/api/v1/users/me/statuses/{statusId}` for a status they own
- **THEN** the status's `deleted_at` is set, its preference row is removed by cascade, and the server returns 200

#### Scenario: System status is hidden for the user instead of rejected
- **WHEN** an authenticated user sends DELETE for a system status (`is_default = true`)
- **THEN** the system status's preference row is deleted (hiding it for this user), the global status is unchanged, and the server returns 200

#### Scenario: Already-hidden system status delete is a no-op
- **WHEN** the user attempts to delete a system status that has no preference row for them
- **THEN** the server returns 404 Not Found
