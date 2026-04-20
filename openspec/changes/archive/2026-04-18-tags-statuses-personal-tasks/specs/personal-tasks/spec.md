## ADDED Requirements

### Requirement: Authenticated user can create a personal task
An authenticated user SHALL be able to create a task not tied to any sprint or organization. The task MUST have a title and a valid status. The status MUST be a system default or a status owned by the caller.

#### Scenario: Successful personal task creation with system status
- **WHEN** an authenticated user sends POST `/api/v1/users/me/tasks` with a title and a system status ID
- **THEN** a task is created with `sprint = null`, `created_by` set to the caller, and the task is returned with 201

#### Scenario: Successful personal task creation with user-owned status
- **WHEN** the provided status_id belongs to a status owned by the caller
- **THEN** the task is created and returned with 201

#### Scenario: Org-owned status is rejected for personal task
- **WHEN** the provided status_id belongs to an org-scoped status
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Missing title is rejected
- **WHEN** the request body omits the `title` field
- **THEN** the server returns 422 Unprocessable Entity

### Requirement: User can list all tasks they created or are assigned to
An authenticated user SHALL be able to retrieve all active tasks where they are the creator or an assignee. This includes both personal tasks (sprint = null) and sprint tasks.

#### Scenario: Successful personal task listing
- **WHEN** an authenticated user sends GET `/api/v1/users/me/tasks`
- **THEN** the server returns 200 with tasks where `created_by = caller` OR `caller` is in `task_assignees`

#### Scenario: Deleted tasks are excluded
- **WHEN** some tasks have `deleted_at` set
- **THEN** those tasks are not included in the response

#### Scenario: Tasks created by other users and not assigned to caller are excluded
- **WHEN** a task was created by another user and the caller is not in its assignees
- **THEN** that task does not appear in the response

### Requirement: User can update a personal task they created
An authenticated user SHALL be able to update the title, description, or status of a personal task they created. Status changes follow the same validation as creation.

#### Scenario: Successful personal task update
- **WHEN** an authenticated user sends PATCH `/api/v1/users/me/tasks/{taskId}` with new fields on a task they created
- **THEN** the task is updated and returned with 200

#### Scenario: Task created by another user returns 403
- **WHEN** the taskId was created by a different user
- **THEN** the server returns 403 Forbidden

#### Scenario: Org-owned status rejected on update
- **WHEN** the new status_id belongs to an org-scoped status
- **THEN** the server returns 422 Unprocessable Entity

### Requirement: User can soft-delete a personal task they created
An authenticated user SHALL be able to delete a personal task they created by setting its `deleted_at` timestamp.

#### Scenario: Successful personal task deletion
- **WHEN** an authenticated user sends DELETE `/api/v1/users/me/tasks/{taskId}` on a task they created
- **THEN** the task's `deleted_at` is set and the server returns 200

#### Scenario: Task created by another user returns 403
- **WHEN** the taskId was created by a different user
- **THEN** the server returns 403 Forbidden
