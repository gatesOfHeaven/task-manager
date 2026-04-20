## ADDED Requirements

### Requirement: Authenticated user can create a personal tag
An authenticated user SHALL be able to create a tag scoped to themselves. The tag MUST have a name and a color. Personal tags are only visible to their owner.

#### Scenario: Successful personal tag creation
- **WHEN** an authenticated user sends POST `/api/v1/users/me/tags` with valid name and color
- **THEN** a new tag is created with `user_id` set to the caller's ID and `organization_id` null, returned with 201

#### Scenario: Missing color is rejected
- **WHEN** the request body omits the `color` field
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Unauthenticated request is rejected
- **WHEN** no valid auth token is provided
- **THEN** the server returns 401 Unauthorized

### Requirement: User can list their personal tags
An authenticated user SHALL be able to retrieve all active personal tags they own.

#### Scenario: Successful personal tags listing
- **WHEN** an authenticated user sends GET `/api/v1/users/me/tags`
- **THEN** the server returns 200 with only tags where `user_id` matches the caller

#### Scenario: Other users' tags are not included
- **WHEN** other users have personal tags
- **THEN** those tags do not appear in the caller's response

### Requirement: User can update their personal tag
An authenticated user SHALL be able to update the name or color of a tag they own.

#### Scenario: Successful personal tag update
- **WHEN** an authenticated user sends PATCH `/api/v1/users/me/tags/{tagId}` with new fields
- **THEN** the tag is updated and returned with 200

#### Scenario: Tag owned by another user returns 404
- **WHEN** the tagId belongs to a different user
- **THEN** the server returns 404 Not Found

### Requirement: User can soft-delete their personal tag
An authenticated user SHALL be able to delete a personal tag they own.

#### Scenario: Successful personal tag deletion
- **WHEN** an authenticated user sends DELETE `/api/v1/users/me/tags/{tagId}`
- **THEN** the tag's `deleted_at` is set and the server returns 200

#### Scenario: Already deleted tag returns 404
- **WHEN** the tagId has `deleted_at` already set
- **THEN** the server returns 404 Not Found
