## ADDED Requirements

### Requirement: Org member can reorder org statuses
An authenticated org member with `org:manage_status` permission SHALL be able to reorder the statuses visible to their organization by submitting an ordered list of status IDs. The server MUST upsert all preference rows atomically. System statuses omitted from the list are hidden. Org-owned statuses MUST all be included — omitting an org-owned status is rejected.

#### Scenario: Successful reorder
- **WHEN** an org member sends PUT `/api/v1/organizations/{orgId}/statuses/reorder` with a valid ordered list of status IDs
- **THEN** preference rows are upserted with positions 0, 1, 2, ... and the updated ordered list is returned with 200

#### Scenario: Omitting a system status hides it
- **WHEN** the ordered list omits a system status ID
- **THEN** that system status's preference row is deleted and it no longer appears in the org's list

#### Scenario: Omitting an org-owned status is rejected
- **WHEN** the ordered list omits a status owned by the org (not a system status)
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Unknown or foreign status ID is rejected
- **WHEN** the ordered list contains a status ID that does not exist or belongs to another org
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Insufficient permissions
- **WHEN** an org member without `org:manage_status` sends the request
- **THEN** the server returns 403 Forbidden

### Requirement: User can reorder their personal statuses
An authenticated user SHALL be able to reorder their visible statuses by submitting an ordered list of status IDs. System statuses omitted from the list are hidden. Personal statuses the user owns MUST all be included.

#### Scenario: Successful user reorder
- **WHEN** an authenticated user sends PUT `/api/v1/users/me/statuses/reorder` with a valid ordered list of status IDs
- **THEN** preference rows are upserted and the ordered list is returned with 200

#### Scenario: Omitting a system status hides it for the user
- **WHEN** the ordered list omits a system status ID
- **THEN** that system status preference row is deleted and it no longer appears in the user's list

#### Scenario: Omitting a personal status is rejected
- **WHEN** the ordered list omits a status owned by the user
- **THEN** the server returns 422 Unprocessable Entity
