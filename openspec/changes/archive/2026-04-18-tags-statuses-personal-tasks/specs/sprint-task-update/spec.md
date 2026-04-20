## MODIFIED Requirements

### Requirement: Sprint task status update must use org or system status
When updating a sprint task's status, the system SHALL validate that the new status is either a system default (`is_default = true`) or belongs to the same organization as the sprint's project. User-owned statuses SHALL NOT be accepted.

#### Scenario: System status is accepted on sprint task update
- **WHEN** a user updates a sprint task's status to one where `is_default = true`
- **THEN** the task is updated successfully and returned with 200

#### Scenario: Org-scoped status matching the sprint's org is accepted on update
- **WHEN** a user updates a sprint task's status to one where `organization` matches the sprint's project's organization
- **THEN** the task is updated successfully and returned with 200

#### Scenario: User-owned status is rejected on sprint task update
- **WHEN** a user updates a sprint task with a status where `created_by` is set and `organization` is null and `is_default = false`
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Status from a different org is rejected on update
- **WHEN** a user updates a sprint task with a status belonging to a different organization
- **THEN** the server returns 422 Unprocessable Entity
