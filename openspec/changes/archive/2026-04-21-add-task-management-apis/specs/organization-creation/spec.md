## MODIFIED Requirements

### Requirement: Seed default statuses on org creation
When a new organization is successfully created, the system SHALL automatically create 3 org-scoped statuses within the same creation transaction: "Backlog", "In Progress", and "Done". These statuses SHALL have `organization` set to the new org's ID, `user_id` set to null, and `created_by` set to the creating user. If status seeding fails, the entire org creation transaction MUST be rolled back.

#### Scenario: Org creation seeds default statuses
- **WHEN** a user successfully creates a new organization
- **THEN** the org has 3 statuses: "Backlog", "In Progress", "Done" immediately available for use in project tasks

#### Scenario: Status seeding failure rolls back org creation
- **WHEN** inserting any of the 3 default statuses fails
- **THEN** the organization record is also rolled back and creation returns HTTP 500
