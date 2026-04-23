## ADDED Requirements

### Requirement: Create task
An authenticated user SHALL be able to create a task. A task MUST have a title and a status_id. Sprint, parent, and description are optional. The `created_by` field is set to the authenticated user.

If `sprint_id` is provided, the caller MUST have `task:create` permission in the sprint's project.

#### Scenario: Create standalone task (no sprint)
- **WHEN** `POST /api/v1/tasks` is called with a valid title and status_id, no sprint_id
- **THEN** the system creates and returns the task with HTTP 201, sprint is null

#### Scenario: Create task in sprint
- **WHEN** `POST /api/v1/tasks` is called with title, status_id, and a valid sprint_id by a user with `task:create` in the sprint's project
- **THEN** the system creates and returns the task with HTTP 201, sprint is set

#### Scenario: Create task in sprint without permission
- **WHEN** the caller lacks `task:create` in the sprint's project
- **THEN** the system returns HTTP 403

#### Scenario: Missing required fields
- **WHEN** title or status_id is missing from the request body
- **THEN** the system returns HTTP 400

### Requirement: List my tasks
An authenticated user SHALL be able to list all tasks they created or are assigned to. The response MUST deduplicate tasks that appear in both sets.

#### Scenario: List returns merged tasks
- **WHEN** `GET /api/v1/tasks` is called by an authenticated user
- **THEN** the system returns all non-deleted tasks where `created_by = caller OR task is assigned to caller`, ordered by created_at descending

### Requirement: Get task by ID
An authenticated user SHALL be able to retrieve a task by ID, provided they are the creator, an assignee, or a member of the task's project (if the task has a sprint).

#### Scenario: Caller is creator
- **WHEN** `GET /api/v1/tasks/{taskId}` is called by the task's creator
- **THEN** the system returns the task with HTTP 200

#### Scenario: Caller has project read access
- **WHEN** the task has a sprint and the caller has `task:read` in the sprint's project
- **THEN** the system returns the task with HTTP 200

#### Scenario: Caller has no access
- **WHEN** the task belongs to a project and the caller has no project membership
- **THEN** the system returns HTTP 403

#### Scenario: Task not found
- **WHEN** taskId does not exist or is soft-deleted
- **THEN** the system returns HTTP 404

### Requirement: Update task
The task creator or a project member with `task:update` SHALL be able to update a task's title, description, status, sprint, and pr fields.

If the task has a sprint, the caller MUST have `task:update` in the sprint's project.

#### Scenario: Successful update by creator (no sprint)
- **WHEN** `PUT /api/v1/tasks/{taskId}` is called by the creator of a sprintless task
- **THEN** the system updates and returns the task with HTTP 200

#### Scenario: Successful update by project member
- **WHEN** the task has a sprint and the caller has `task:update` in the project
- **THEN** the system updates and returns the task with HTTP 200

#### Scenario: Caller lacks update permission
- **WHEN** the task has a sprint and the caller lacks `task:update`
- **THEN** the system returns HTTP 403

### Requirement: Patch task status
An authorized user SHALL be able to update only the status of a task via a dedicated shortcut endpoint, without sending the full task body.

#### Scenario: Successful status patch
- **WHEN** `PATCH /api/v1/tasks/{taskId}/status` is called with a valid status_id by an authorized caller
- **THEN** the system updates only the status field and returns the full task with HTTP 200

#### Scenario: Invalid status_id
- **WHEN** the provided status_id does not exist
- **THEN** the system returns HTTP 400

### Requirement: Delete task
The task creator or a project member with `task:delete` SHALL be able to soft-delete a task.

#### Scenario: Successful deletion by creator
- **WHEN** `DELETE /api/v1/tasks/{taskId}` is called by the creator of a sprintless task
- **THEN** the system sets `deleted_at` and returns HTTP 200

#### Scenario: Successful deletion by project member
- **WHEN** the task has a sprint and the caller has `task:delete` in the project
- **THEN** the system sets `deleted_at` and returns HTTP 200

#### Scenario: Task already deleted
- **WHEN** taskId refers to a soft-deleted task
- **THEN** the system returns HTTP 404
