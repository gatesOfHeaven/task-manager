## ADDED Requirements

### Requirement: Org overview analytics
The system SHALL return aggregate statistics for an organization when the caller has `org:statistics` permission. Stats include total project count, active sprint count, member count, and task count. Optional `startDate`/`endDate` query params filter which tasks and sprints are counted.

#### Scenario: Successful org overview fetch
- **WHEN** an authenticated user with `org:statistics` permission sends GET `/api/v1/organizations/{orgId}/analytics/overview`
- **THEN** the system returns 200 with `{ projectsCount, activeSprintsCount, membersCount, tasksCount }`

#### Scenario: Date range filter applied
- **WHEN** the request includes valid `startDate` and `endDate` query params
- **THEN** only tasks and sprints within that date window are counted

#### Scenario: Invalid date range rejected
- **WHEN** `startDate` is after `endDate`
- **THEN** the system returns 400 with error code `INVALID_DATE_RANGE`

#### Scenario: Caller lacks org:statistics
- **WHEN** the caller does not have `org:statistics` permission
- **THEN** the system returns 403

#### Scenario: Org not found
- **WHEN** the `orgId` does not match any organization
- **THEN** the system returns 404 with error code `ORGANIZATION_NOT_FOUND`

---

### Requirement: Org projects summary
The system SHALL return per-project statistics for every project in the organization, sorted by creation date descending, when the caller has `org:statistics` permission. Supports pagination via `limit` and `offset`.

#### Scenario: Successful projects summary fetch
- **WHEN** an authenticated user with `org:statistics` sends GET `/api/v1/organizations/{orgId}/analytics/projects`
- **THEN** the system returns 200 with `{ total, projects: [{ id, code, name, tasksCount, activeSprintsCount, membersCount, lastActivityAt }] }`

#### Scenario: lastActivityAt reflects most recent task or sprint update
- **WHEN** a project has tasks and sprints
- **THEN** `lastActivityAt` equals the maximum of all task `updated_at` and sprint `updated_at` values for that project

#### Scenario: lastActivityAt is null for empty projects
- **WHEN** a project has no tasks and no sprints
- **THEN** `lastActivityAt` is null

#### Scenario: Pagination applied
- **WHEN** `limit=10&offset=20` are provided
- **THEN** the response returns at most 10 projects starting from offset 20, and `total` reflects the full unpaginated count

#### Scenario: Invalid pagination rejected
- **WHEN** `limit` or `offset` is negative or non-integer
- **THEN** the system returns 400 with error code `INVALID_PAGINATION`

---

### Requirement: Org member activity
The system SHALL return per-member task assignment counts across all projects in the organization when the caller has `org:statistics` permission.

#### Scenario: Successful member activity fetch
- **WHEN** an authenticated user with `org:statistics` sends GET `/api/v1/organizations/{orgId}/analytics/members`
- **THEN** the system returns 200 with `{ members: [{ userId, name, email, roleName, assignedTasksCount }] }`

#### Scenario: Only active members returned
- **WHEN** the org has inactive members
- **THEN** inactive members are excluded from the response

#### Scenario: Date range filter applied to assignments
- **WHEN** `startDate` and `endDate` are provided
- **THEN** only task assignments created within that date window contribute to `assignedTasksCount`
