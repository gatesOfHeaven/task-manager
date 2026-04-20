## ADDED Requirements

### Requirement: Create a task inside a sprint
The system SHALL create a new task bound to the sprint identified by `sprintId` when the caller has `task:create` permission in the sprint's project. The sprint is derived from the path — callers MUST NOT pass `sprint_id` in the request body.

#### Scenario: Successful creation
- **WHEN** an authenticated project member with `task:create` sends `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks` with a valid body containing `title` and `status_id`
- **THEN** the system returns `201 Created` with the new `TaskResponse`; the task's `sprint` field equals `sprintId`

#### Scenario: Optional description and parent
- **WHEN** the request body includes `description` and/or `parent_id`
- **THEN** those fields are persisted and reflected in the response

#### Scenario: Missing required fields
- **WHEN** `title` or `status_id` is absent from the body
- **THEN** the system returns `400 Bad Request`

#### Scenario: Invalid status_id format
- **WHEN** `status_id` is not a valid UUID
- **THEN** the system returns `400 Bad Request`

#### Scenario: Sprint not found
- **WHEN** the `sprintId` does not exist or is soft-deleted
- **THEN** the system returns `404 Not Found`

#### Scenario: Sprint belongs to a different project
- **WHEN** the sprint's `project` field does not match the `projectId` path param
- **THEN** the system returns `404 Not Found`

#### Scenario: Caller is not a project member
- **WHEN** the authenticated user is not a member of the project
- **THEN** the system returns `403 Forbidden`

#### Scenario: Caller lacks task:create permission
- **WHEN** the caller is a project member but their role does not include `task:create`
- **THEN** the system returns `403 Forbidden`
