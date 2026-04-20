## ADDED Requirements

### Requirement: Create sprint
A project member with `project:manage_sprints` permission SHALL be able to create a sprint for a project by providing a name, start date, end date, and optional description. The system MUST reject the request if the date range overlaps with any existing sprint in the same project, or if `start_date >= end_date`.

#### Scenario: Successful creation
- **WHEN** a user with `project:manage_sprints` posts valid sprint data with non-overlapping dates
- **THEN** the system creates the sprint and returns it with HTTP 201

#### Scenario: Overlapping sprint dates rejected
- **WHEN** a user creates a sprint whose date range overlaps an existing sprint in the same project
- **THEN** the system returns HTTP 422 with an error indicating date overlap

#### Scenario: Invalid date range rejected
- **WHEN** `start_date` is equal to or after `end_date`
- **THEN** the system returns HTTP 422

#### Scenario: Insufficient permissions
- **WHEN** a user without `project:manage_sprints` attempts to create a sprint
- **THEN** the system returns HTTP 403

### Requirement: List sprints
A project member with `project:read` permission SHALL be able to list all sprints for a project. When the query param `active=true` is provided, the system SHALL return only sprints where `start_date <= now() <= end_date`.

#### Scenario: List all sprints
- **WHEN** a user with `project:read` sends GET without query params
- **THEN** the system returns all non-deleted sprints ordered by `start_date` ascending

#### Scenario: List active sprints only
- **WHEN** a user sends GET with `?active=true`
- **THEN** the system returns only sprints where the current time falls within `[start_date, end_date]`

#### Scenario: Empty list
- **WHEN** the project has no sprints
- **THEN** the system returns HTTP 200 with an empty array

### Requirement: Get sprint by ID
A project member with `project:read` permission SHALL be able to fetch a single sprint by its ID. The system MUST return 404 if the sprint does not exist or belongs to a different project.

#### Scenario: Successful retrieval
- **WHEN** a user with `project:read` requests a sprint that exists in the project
- **THEN** the system returns the sprint with HTTP 200

#### Scenario: Sprint not found
- **WHEN** the sprint ID does not exist or belongs to another project
- **THEN** the system returns HTTP 404

### Requirement: Update sprint
A project member with `project:manage_sprints` permission SHALL be able to update a sprint's name, description, start date, and end date. The system MUST reject updates that would cause the sprint's new date range to overlap with any other sprint in the same project, or result in `start_date >= end_date`.

#### Scenario: Successful update
- **WHEN** a user with `project:manage_sprints` provides valid updated data with non-overlapping dates
- **THEN** the system updates the sprint and returns the updated resource with HTTP 200

#### Scenario: Update with only name/description change
- **WHEN** dates are unchanged and only name or description is updated
- **THEN** the system accepts the update without triggering a false overlap error

#### Scenario: Overlap with another sprint rejected
- **WHEN** updated dates overlap with a different sprint in the same project
- **THEN** the system returns HTTP 422

#### Scenario: Sprint not found
- **WHEN** the sprint ID does not exist or belongs to another project
- **THEN** the system returns HTTP 404

### Requirement: Delete sprint
A project member with `project:manage_sprints` permission SHALL be able to soft-delete a sprint. Deleting a sprint SHALL set `deleted_at` but MUST NOT delete associated tasks (tasks keep `sprint` reference via `ON DELETE SET NULL`).

#### Scenario: Successful deletion
- **WHEN** a user with `project:manage_sprints` deletes an existing sprint
- **THEN** the system sets `deleted_at` on the sprint and returns HTTP 200

#### Scenario: Sprint not found
- **WHEN** the sprint ID does not exist or belongs to another project
- **THEN** the system returns HTTP 404

#### Scenario: Tasks are not deleted
- **WHEN** a sprint with tasks is deleted
- **THEN** associated tasks remain, with their `sprint` field set to NULL by the DB cascade rule
