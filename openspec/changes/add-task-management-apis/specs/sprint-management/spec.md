## ADDED Requirements

### Requirement: Create sprint
A project member with `project:manage_sprints` permission SHALL be able to create a sprint under a project. A sprint MUST have a name, start_date, and end_date.

#### Scenario: Successful sprint creation
- **WHEN** an authenticated user with `project:manage_sprints` sends `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints` with valid name, start_date, end_date
- **THEN** the system creates and returns the sprint with HTTP 201

#### Scenario: Missing required fields
- **WHEN** the request body is missing `name`, `start_date`, or `end_date`
- **THEN** the system returns HTTP 400

#### Scenario: Caller lacks manage_sprints permission
- **WHEN** an authenticated user without `project:manage_sprints` sends the create request
- **THEN** the system returns HTTP 403

### Requirement: List sprints by project
A project member SHALL be able to list all sprints for a project. An optional `active=true` query param SHALL filter to sprints whose date range includes the current time.

#### Scenario: List all sprints
- **WHEN** `GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints` is called by a project member
- **THEN** the system returns all non-deleted sprints ordered by start_date ascending

#### Scenario: List active sprints only
- **WHEN** `GET .../sprints?active=true` is called
- **THEN** the system returns only sprints where `start_date <= now() AND end_date >= now()`

### Requirement: Get sprint by ID
A project member SHALL be able to retrieve a single sprint by its ID.

#### Scenario: Sprint found
- **WHEN** `GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}` is called by a project member
- **THEN** the system returns the sprint with HTTP 200

#### Scenario: Sprint not found
- **WHEN** the sprintId does not exist or is soft-deleted
- **THEN** the system returns HTTP 404

### Requirement: Update sprint
A project member with `project:manage_sprints` SHALL be able to update a sprint's name, description, start_date, and end_date.

#### Scenario: Successful update
- **WHEN** `PUT /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}` is called with valid fields by a user with `project:manage_sprints`
- **THEN** the system updates and returns the sprint with HTTP 200

#### Scenario: Caller lacks permission
- **WHEN** the caller does not have `project:manage_sprints`
- **THEN** the system returns HTTP 403

### Requirement: Delete sprint
A project member with `project:manage_sprints` SHALL be able to soft-delete a sprint.

#### Scenario: Successful deletion
- **WHEN** `DELETE /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}` is called by a user with `project:manage_sprints`
- **THEN** the system sets `deleted_at` and returns the deleted sprint with HTTP 200

#### Scenario: Sprint already deleted
- **WHEN** the sprintId refers to a soft-deleted sprint
- **THEN** the system returns HTTP 404
