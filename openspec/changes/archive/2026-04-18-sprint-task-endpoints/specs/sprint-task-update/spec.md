## ADDED Requirements

### Requirement: Update a task within a sprint
The system SHALL update a task identified by `taskId` within the sprint identified by `sprintId` when the caller has `task:update` permission in the sprint's project. All body fields are optional; only non-empty fields overwrite existing values. The `status_id` field enables drag-to-column behaviour on the board.

#### Scenario: Successful update
- **WHEN** an authenticated project member with `task:update` sends `PUT /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}` with at least one non-empty body field
- **THEN** the system returns `200 OK` with the updated `TaskResponse`

#### Scenario: Status change (drag to column)
- **WHEN** the body contains only `status_id` with a valid UUID
- **THEN** the task's status is updated and the response reflects the new status

#### Scenario: Empty body is a no-op
- **WHEN** all body fields are absent or empty strings
- **THEN** the system returns `200 OK` with the task unchanged

#### Scenario: Task does not belong to the sprint
- **WHEN** the task exists but its `sprint` field does not match `sprintId`
- **THEN** the system returns `404 Not Found`

#### Scenario: Sprint belongs to a different project
- **WHEN** the sprint's `project` field does not match the `projectId` path param
- **THEN** the system returns `404 Not Found`

#### Scenario: Task not found
- **WHEN** `taskId` does not exist or is deleted
- **THEN** the system returns `404 Not Found`

#### Scenario: Sprint not found
- **WHEN** `sprintId` does not exist or is deleted
- **THEN** the system returns `404 Not Found`

#### Scenario: Caller is not a project member
- **WHEN** the authenticated user is not a member of the project
- **THEN** the system returns `403 Forbidden`

#### Scenario: Caller lacks task:update permission
- **WHEN** the caller is a project member but their role does not include `task:update`
- **THEN** the system returns `403 Forbidden`

#### Scenario: Invalid taskId or sprintId format
- **WHEN** either `taskId` or `sprintId` is not a valid UUID
- **THEN** the system returns `400 Bad Request`
