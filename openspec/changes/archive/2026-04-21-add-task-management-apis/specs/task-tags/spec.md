## ADDED Requirements

### Requirement: Add tag to task
An authorized user SHALL be able to add a tag to a task. If the task has a sprint, the caller MUST have `task:manage_tags` in the sprint's project. If the task has no sprint, the task creator may add tags.

#### Scenario: Successful tag addition (project task)
- **WHEN** `POST /api/v1/tasks/{taskId}/tags` is called with a valid tag_id by a caller with `task:manage_tags`
- **THEN** the system adds the tag and returns HTTP 201

#### Scenario: Successful tag addition (standalone task)
- **WHEN** the task has no sprint and the caller is the task creator
- **THEN** the system adds the tag and returns HTTP 201

#### Scenario: Tag already on task
- **WHEN** the tag_id is already associated with the task
- **THEN** the system returns HTTP 409 (conflict)

#### Scenario: Caller lacks manage_tags permission
- **WHEN** the task has a sprint and the caller lacks `task:manage_tags`
- **THEN** the system returns HTTP 403

### Requirement: List tags on task
An authorized user SHALL be able to list all tags applied to a task, ordered alphabetically by tag name.

#### Scenario: Successful list
- **WHEN** `GET /api/v1/tasks/{taskId}/tags` is called by an authorized caller
- **THEN** the system returns all non-deleted tags on the task ordered by name ascending

### Requirement: Remove tag from task
An authorized user SHALL be able to remove a specific tag from a task.

#### Scenario: Successful removal
- **WHEN** `DELETE /api/v1/tasks/{taskId}/tags/{tagId}` is called by an authorized caller
- **THEN** the system removes the tag association and returns HTTP 200

#### Scenario: Tag not on task
- **WHEN** tagId is not associated with the task
- **THEN** the system returns HTTP 404
