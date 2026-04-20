## ADDED Requirements

### Requirement: Org member can create a tag for their organization
An authenticated user with `task:manage_tags` permission in at least one project of the organization SHALL be able to create a tag scoped to that organization. The tag MUST have a name and a color. The created tag is visible to all members of the organization.

#### Scenario: Successful org tag creation
- **WHEN** an authenticated org member with `task:manage_tags` sends POST `/api/v1/organizations/{orgId}/tags` with valid name and color
- **THEN** a new tag is created with `organization_id` set and `user_id` null, and the tag is returned with 201

#### Scenario: Missing color is rejected
- **WHEN** the request body omits the `color` field
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Non-member cannot create org tag
- **WHEN** a user who is not a member of the organization sends the request
- **THEN** the server returns 403 Forbidden

### Requirement: Org member can list tags for their organization
An authenticated org member SHALL be able to retrieve all active (non-deleted) tags belonging to their organization.

#### Scenario: Successful org tags listing
- **WHEN** an authenticated org member sends GET `/api/v1/organizations/{orgId}/tags`
- **THEN** the server returns 200 with an array of tags where each tag has `organization_id` matching the org

#### Scenario: Deleted tags are excluded
- **WHEN** some tags have `deleted_at` set
- **THEN** those tags are not included in the response

### Requirement: Org tag owner can update a tag
An authenticated user with `task:manage_tags` SHALL be able to update the name or color of an org tag.

#### Scenario: Successful org tag update
- **WHEN** an authorized user sends PATCH `/api/v1/organizations/{orgId}/tags/{tagId}` with a new name or color
- **THEN** the tag is updated and returned with 200

#### Scenario: Tag belonging to different org is not found
- **WHEN** the tagId exists but belongs to a different organization
- **THEN** the server returns 404 Not Found

### Requirement: Org tag can be soft-deleted
An authenticated user with `task:manage_tags` SHALL be able to delete an org tag by setting its `deleted_at` timestamp.

#### Scenario: Successful org tag deletion
- **WHEN** an authorized user sends DELETE `/api/v1/organizations/{orgId}/tags/{tagId}`
- **THEN** the tag's `deleted_at` is set and the server returns 200

#### Scenario: Already deleted tag returns 404
- **WHEN** the tagId has `deleted_at` already set
- **THEN** the server returns 404 Not Found
