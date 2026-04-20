## MODIFIED Requirements

### Requirement: Seed default statuses on user registration
When a new user successfully registers, the system SHALL automatically create 3 user-scoped statuses within the same registration transaction: "Backlog", "In Progress", and "Done". These statuses SHALL have `user_id` set to the new user's ID and `organization` set to null. If status seeding fails, the entire registration transaction MUST be rolled back.

#### Scenario: Registration creates default statuses
- **WHEN** a new user successfully registers
- **THEN** the user has 3 personal statuses: "Backlog", "In Progress", "Done" immediately available

#### Scenario: Status seeding failure rolls back registration
- **WHEN** inserting any of the 3 default statuses fails
- **THEN** the user record is also rolled back and registration returns HTTP 500
