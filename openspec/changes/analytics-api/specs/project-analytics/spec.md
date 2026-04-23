## ADDED Requirements

### Requirement: Project overview analytics
The system SHALL return a snapshot of a single project including sprint counts, tasks grouped by status, and recent activity when the caller has `project:read` permission within the project OR `org:statistics` at the org level.

#### Scenario: Successful project overview fetch
- **WHEN** an eligible caller sends GET `/api/v1/organizations/{orgId}/projects/{projectId}/analytics/overview`
- **THEN** the system returns 200 with `{ sprintsCount, activeSprintsCount, completedSprintsCount, membersCount, tasksCount, tasksByStatus, recentActivity }`

#### Scenario: tasksByStatus groups all tasks by current status
- **WHEN** the project has tasks across multiple statuses
- **THEN** `tasksByStatus` contains one entry per status with `{ statusId, statusName, count }`

#### Scenario: recentActivity sourced from task_events
- **WHEN** recent status-change events exist for the project's tasks
- **THEN** `recentActivity` returns up to 10 most recent events with `{ userId, userName, action, entityId, entityType, occurredAt }`

#### Scenario: Org:statistics holder can access any project
- **WHEN** a user with `org:statistics` but no project membership calls the endpoint
- **THEN** the system returns 200 (not 403)

#### Scenario: Caller with only project:read for a different project is denied
- **WHEN** a user has `project:read` on project A but requests analytics for project B
- **THEN** the system returns 403

#### Scenario: Project not found
- **WHEN** `projectId` does not exist within the given org
- **THEN** the system returns 404 with error code `PROJECT_NOT_FOUND`

---

### Requirement: Project sprint metrics
The system SHALL return per-sprint task counts for all sprints in a project, paginated. An optional `sprintId` param returns metrics for a single sprint.

#### Scenario: Successful sprint metrics fetch
- **WHEN** an eligible caller sends GET `/api/v1/organizations/{orgId}/projects/{projectId}/analytics/sprints`
- **THEN** the system returns 200 with `{ total, sprints: [{ id, name, startDate, endDate, tasksCount }] }`

#### Scenario: Single sprint filter
- **WHEN** `sprintId` is provided and valid
- **THEN** the response contains exactly one sprint entry

#### Scenario: Sprint not found
- **WHEN** `sprintId` is provided but does not exist in the project
- **THEN** the system returns 404 with error code `SPRINT_NOT_FOUND`

#### Scenario: Pagination applied
- **WHEN** `limit` and `offset` are provided
- **THEN** response is paginated accordingly and `total` reflects the full count

---

### Requirement: Project task time-series
The system SHALL return time-series data of tasks created and moved-to-non-default-status per interval within a mandatory date window.

#### Scenario: Successful time-series fetch
- **WHEN** an eligible caller provides valid `startDate` and `endDate` and sends GET `/api/v1/organizations/{orgId}/projects/{projectId}/analytics/tasks`
- **THEN** the system returns 200 with `{ interval, series: [{ periodStart, periodEnd, created, completed }], summary: { totalCreated, totalCompleted, averageVelocity, peakVelocityPeriod } }`

#### Scenario: Periods with zero activity still appear in series
- **WHEN** no tasks were created or updated in a period within the window
- **THEN** that period appears in `series` with `created: 0` and `completed: 0`

#### Scenario: "Completed" means moved to non-default status
- **WHEN** a task's `updated_at` falls in a period AND its current status is not the org's default status
- **THEN** it counts toward `completed` for that period

#### Scenario: Missing date range rejected
- **WHEN** `startDate` or `endDate` is absent
- **THEN** the system returns 400 with error code `MISSING_DATE_RANGE`

#### Scenario: Invalid interval rejected
- **WHEN** `interval` is not one of `day`, `week`, `month`
- **THEN** the system returns 400 with error code `INVALID_INTERVAL`

#### Scenario: Date range too large rejected
- **WHEN** the requested window exceeds 2 years
- **THEN** the system returns 400 with error code `DATE_RANGE_TOO_LARGE`

---

### Requirement: Project team activity
The system SHALL return per-member task assignment counts within a project for an optional date window.

#### Scenario: Successful team activity fetch
- **WHEN** an eligible caller sends GET `/api/v1/organizations/{orgId}/projects/{projectId}/analytics/team`
- **THEN** the system returns 200 with `{ members: [{ userId, name, email, role, assignedTasksCount }] }`

#### Scenario: Date range filter applied to assignments
- **WHEN** `startDate` and `endDate` are provided
- **THEN** only task assignments created within that date window contribute to `assignedTasksCount`

#### Scenario: Members with zero assignments still appear
- **WHEN** a project member has no assigned tasks in the window
- **THEN** that member still appears in the list with `assignedTasksCount: 0`
