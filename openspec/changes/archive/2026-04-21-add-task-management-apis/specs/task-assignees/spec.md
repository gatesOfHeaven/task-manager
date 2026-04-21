## ADDED Requirements

### Requirement: Assign user to task
An authorized user SHALL be able to assign another user to a task. If the task has a sprint, the caller MUST have `task:assign` in the sprint's project. If the task has no sprint, the task creator may assign.

#### Scenario: Successful assignment (project task)
- **WHEN** `POST /api/v1/tasks/{taskId}/assignees` is called with a valid user_id by a caller with `task:assign`
- **THEN** the system creates the assignment and returns HTTP 201

#### Scenario: Successful assignment (standalone task)
- **WHEN** the task has no sprint and the caller is the task creator
- **THEN** the system creates the assignment and returns HTTP 201

#### Scenario: User already assigned
- **WHEN** the user_id is already assigned to the task
- **THEN** the system returns HTTP 409 (conflict)

#### Scenario: Caller lacks assign permission
- **WHEN** the task has a sprint and the caller lacks `task:assign`
- **THEN** the system returns HTTP 403

### Requirement: List task assignees
An authorized user SHALL be able to list all users assigned to a task.

#### Scenario: Successful list
- **WHEN** `GET /api/v1/tasks/{taskId}/assignees` is called by an authorized caller
- **THEN** the system returns the list of assigned users (id, name, email) ordered by assignment time ascending

### Requirement: Unassign user from task
An authorized user SHALL be able to remove a specific user's assignment from a task.

#### Scenario: Successful unassignment
- **WHEN** `DELETE /api/v1/tasks/{taskId}/assignees/{userId}` is called by an authorized caller
- **THEN** the system removes the assignment and returns HTTP 200

#### Scenario: Assignment not found
- **WHEN** userId is not assigned to the task
- **THEN** the system returns HTTP 404
