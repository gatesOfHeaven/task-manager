## ADDED Requirements

### Requirement: Status preferences table controls visibility and ordering
The system SHALL maintain a `status_preferences` table with columns `(id, status_id, org_id, user_id, position)`. A row's presence means the status is visible for that org/user at the given position. The absence of a row means the status is hidden (strict mode). Exactly one of `org_id` or `user_id` MUST be non-null per row.

#### Scenario: Row present means visible
- **WHEN** a status has a preference row for a given org/user
- **THEN** it appears in that org/user's list response, ordered by `position` ascending

#### Scenario: Row absent means hidden
- **WHEN** a status has no preference row for a given org/user
- **THEN** it does not appear in that org/user's list response

#### Scenario: Uniqueness enforced per scope
- **WHEN** a preference row already exists for a given `(status_id, org_id)` or `(status_id, user_id)` pair
- **THEN** a duplicate insert is rejected (unique constraint)

### Requirement: System status preferences are seeded on org creation
The system SHALL insert preference rows for all current system statuses (`is_default = true`) when an organization is created. Positions are assigned in `created_at` ascending order of the system statuses.

#### Scenario: New org sees all system statuses
- **WHEN** a new organization is created
- **THEN** all system statuses appear in that org's status list with positions reflecting their `created_at` order

#### Scenario: Seeding is idempotent
- **WHEN** seeding is attempted for an org that already has preference rows for some system statuses
- **THEN** only missing rows are inserted, no duplicates are created (`ON CONFLICT DO NOTHING`)

### Requirement: Org status creation auto-inserts preference row
The system SHALL automatically insert a preference row for a newly created org-scoped status, appending it at the end of the org's current preference list (position = current max + 1).

#### Scenario: Created org status appears at end of list
- **WHEN** an org member creates a new org status
- **THEN** the status immediately appears at the end of the org's status list

### Requirement: User status creation seeds system preferences and auto-inserts preference row
The system SHALL insert preference rows for all system statuses the user does not yet have preferences for, then insert a preference row for the newly created user status at the end.

#### Scenario: First personal status creation seeds system statuses
- **WHEN** a user creates their first personal status
- **THEN** all system statuses appear in their list, followed by the new personal status

#### Scenario: Subsequent personal status appended at end
- **WHEN** a user already has preference rows and creates another personal status
- **THEN** only the new status preference row is inserted, at the end
