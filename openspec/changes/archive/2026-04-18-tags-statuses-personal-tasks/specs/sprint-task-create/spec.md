## MODIFIED Requirements

### Requirement: Sprint task status must belong to the task's org or be a system default
When creating a sprint task, the system SHALL validate that the provided status is either a system default (`is_default = true`) or belongs to the same organization as the sprint's project. Statuses owned by individual users SHALL NOT be accepted for sprint tasks.

#### Scenario: System status is accepted on sprint task creation
- **WHEN** a user creates a sprint task with a status where `is_default = true`
- **THEN** the task is created successfully and returned with 201

#### Scenario: Org-scoped status matching the sprint's org is accepted
- **WHEN** a user creates a sprint task with a status where `organization` matches the sprint's project's organization
- **THEN** the task is created successfully and returned with 201

#### Scenario: User-owned status is rejected for sprint task
- **WHEN** a user creates a sprint task with a status where `created_by` is set and `organization` is null and `is_default = false`
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Status from a different org is rejected
- **WHEN** a user creates a sprint task with a status belonging to a different organization
- **THEN** the server returns 422 Unprocessable Entity
