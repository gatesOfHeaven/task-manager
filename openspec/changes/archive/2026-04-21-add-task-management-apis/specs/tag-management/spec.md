## ADDED Requirements

### Requirement: Create org-scoped tag
An org member SHALL be able to create a tag scoped to their organization. The tag MUST have a name and a color (hex string).

#### Scenario: Successful org tag creation
- **WHEN** `POST /api/v1/organizations/{orgId}/tags` is called by an org member with valid name and color
- **THEN** the system creates and returns the tag with HTTP 201, with `organization_id` set and `user_id` null

#### Scenario: Caller not an org member
- **WHEN** the caller is not a member of the org
- **THEN** the system returns HTTP 403

### Requirement: Create user-scoped tag
An authenticated user SHALL be able to create a personal tag not tied to any org.

#### Scenario: Successful personal tag creation
- **WHEN** `POST /api/v1/tags` is called by an authenticated user with valid name and color
- **THEN** the system creates and returns the tag with HTTP 201, with `user_id` set and `organization_id` null

### Requirement: List org tags
An org member SHALL be able to list all tags for an organization, ordered alphabetically by name.

#### Scenario: Successful list
- **WHEN** `GET /api/v1/organizations/{orgId}/tags` is called by an org member
- **THEN** the system returns all non-deleted org tags ordered by name ascending

### Requirement: List user's personal tags
An authenticated user SHALL be able to list their own user-scoped tags.

#### Scenario: Successful list
- **WHEN** `GET /api/v1/tags` is called by an authenticated user
- **THEN** the system returns all non-deleted tags where `user_id = caller`

### Requirement: Get tag by ID
An authenticated user SHALL be able to retrieve a tag by ID if they are the owner (creator of a user-scoped tag or a member of the owning org).

#### Scenario: Tag found and caller authorized
- **WHEN** `GET /api/v1/tags/{tagId}` is called by the owning user or an org member
- **THEN** the system returns the tag with HTTP 200

#### Scenario: Caller not authorized
- **WHEN** the tag belongs to a different user or an org the caller isn't a member of
- **THEN** the system returns HTTP 403

### Requirement: Update tag
The owner of a tag SHALL be able to update its name and color.

#### Scenario: Successful update
- **WHEN** `PUT /api/v1/tags/{tagId}` is called by the authorized owner with valid fields
- **THEN** the system updates and returns the tag with HTTP 200

### Requirement: Delete tag
The owner of a tag SHALL be able to soft-delete it.

#### Scenario: Successful deletion
- **WHEN** `DELETE /api/v1/tags/{tagId}` is called by the authorized owner
- **THEN** the system sets `deleted_at` and returns HTTP 200
