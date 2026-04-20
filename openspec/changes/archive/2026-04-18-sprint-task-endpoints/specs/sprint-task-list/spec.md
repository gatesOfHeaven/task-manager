## ADDED Requirements

### Requirement: List tasks in a sprint
The system SHALL return all non-deleted tasks that belong to the given sprint when the caller has `task:read` permission in the sprint's project.

#### Scenario: Successful list
- **WHEN** an authenticated project member with `task:read` sends `GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks`
- **THEN** the system returns `200 OK` with an array of `TaskResponse` objects for all tasks in the sprint, ordered by `created_at` descending

#### Scenario: Empty sprint returns empty array
- **WHEN** the sprint exists but has no tasks
- **THEN** the system returns `200 OK` with an empty array

#### Scenario: Sprint not found
- **WHEN** the `sprintId` does not exist or is deleted
- **THEN** the system returns `404 Not Found`

#### Scenario: Sprint belongs to a different project
- **WHEN** the sprint's `project` field does not match the `projectId` path param
- **THEN** the system returns `404 Not Found`

#### Scenario: Caller is not a project member
- **WHEN** the authenticated user is not a member of the project
- **THEN** the system returns `403 Forbidden`

#### Scenario: Caller lacks task:read permission
- **WHEN** the caller is a project member but their role does not include `task:read`
- **THEN** the system returns `403 Forbidden`

#### Scenario: Invalid sprintId format
- **WHEN** `sprintId` is not a valid UUID
- **THEN** the system returns `400 Bad Request`
