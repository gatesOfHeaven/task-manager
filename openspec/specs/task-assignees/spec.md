## ADDED Requirements

### Requirement: Task creation accepts optional assignees
The system SHALL allow callers to provide an optional list of user IDs when creating a sprint task or a personal task. Each valid user ID SHALL be inserted into `task_assignees` after the task is created.

#### Scenario: Sprint task created with assignees
- **WHEN** an authenticated project member sends POST `.../sprints/{sprintId}/tasks` with `assigneeIds: ["uuid1", "uuid2"]`
- **THEN** the task is created and both users are recorded as assignees; the response includes `assignees: [{id, name}]`

#### Scenario: Personal task created with assignees
- **WHEN** an authenticated user sends POST `/api/v1/users/me/tasks` with `assigneeIds: ["uuid1"]`
- **THEN** the task is created and the user is recorded as an assignee; the response includes `assignees: [{id, name}]`

#### Scenario: Task created without assignees
- **WHEN** `assigneeIds` is omitted or an empty array
- **THEN** the task is created with no assignees and `assignees: []` in the response

#### Scenario: Invalid UUID in assigneeIds is rejected
- **WHEN** any entry in `assigneeIds` is not a valid UUID
- **THEN** the server returns 422 Unprocessable Entity

### Requirement: Task update replaces assignees atomically
The system SHALL allow callers to provide an optional `assigneeIds` list on task update. When provided, ALL existing assignees MUST be removed and replaced with the new list (replace-all semantics). When omitted, assignees are left unchanged.

#### Scenario: Assignees replaced on sprint task update
- **WHEN** an authenticated project member sends PATCH `.../tasks/{taskId}` with `assigneeIds: ["uuid3"]`
- **THEN** all previous assignees are removed and only the new assignee is recorded

#### Scenario: Assignees cleared by sending empty list
- **WHEN** `assigneeIds: []` is sent on update
- **THEN** all assignees are removed from the task

#### Scenario: Assignees unchanged when field omitted
- **WHEN** the update body does not include `assigneeIds`
- **THEN** the existing assignees remain untouched

### Requirement: Task list and response include embedded assignees
The system SHALL return an `assignees` array on every task response (list and single). Each element SHALL contain the assignee's `id` and `name`. Tasks with no assignees SHALL return an empty array.

#### Scenario: Sprint task list includes assignees per task
- **WHEN** an authenticated project member sends GET `.../sprints/{sprintId}/tasks`
- **THEN** each task object in the response includes `assignees: [{id, name}]`, ordered by assignment time ascending

#### Scenario: Personal task list includes assignees per task
- **WHEN** an authenticated user sends GET `/api/v1/users/me/tasks`
- **THEN** each task object in the response includes `assignees: [{id, name}]`

#### Scenario: Task with no assignees returns empty array
- **WHEN** a task has no entries in `task_assignees`
- **THEN** `assignees: []` is returned (never null)
