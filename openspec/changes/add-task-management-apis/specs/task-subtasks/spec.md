## ADDED Requirements

### Requirement: List subtasks of a task
An authorized user SHALL be able to retrieve all direct children (subtasks) of a task, ordered by created_at ascending.

#### Scenario: Task has subtasks
- **WHEN** `GET /api/v1/tasks/{taskId}/subtasks` is called by an authorized caller
- **THEN** the system returns all non-deleted tasks where `parent = taskId`, ordered by created_at ascending

#### Scenario: Task has no subtasks
- **WHEN** the task has no children
- **THEN** the system returns an empty array with HTTP 200

#### Scenario: Parent task not found
- **WHEN** taskId does not exist or is soft-deleted
- **THEN** the system returns HTTP 404

### Requirement: Create subtask
An authorized user SHALL be able to create a subtask by setting the `parent` field on task creation. The subtask MUST satisfy the same permission rules as regular task creation.

#### Scenario: Create subtask with parent
- **WHEN** `POST /api/v1/tasks` is called with a valid `parent_id` pointing to an existing task
- **THEN** the system creates the task with `parent` set and returns HTTP 201

#### Scenario: Parent task not found
- **WHEN** the `parent_id` does not reference an existing non-deleted task
- **THEN** the system returns HTTP 400
