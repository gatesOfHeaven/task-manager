## ADDED Requirements

### Requirement: Personal task list excludes organization tasks
`GET /api/v1/users/me/tasks` SHALL return only tasks where `sprint IS NULL`, excluding any task that belongs to an organization sprint.

#### Scenario: User assigned to org sprint task does not see it in personal list
- **WHEN** user calls `GET /api/v1/users/me/tasks`
- **THEN** tasks with a non-null `sprint` value are excluded from the response, even if the user created them or is assigned to them

#### Scenario: Personal tasks are still returned
- **WHEN** user calls `GET /api/v1/users/me/tasks`
- **THEN** tasks created via `POST /api/v1/users/me/tasks` (which have `sprint = NULL`) are included in the response
