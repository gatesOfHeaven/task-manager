## 1. Schemas and Middleware

- [x] 1.1 Create `internal/resources/schemas/analytics.go` with all response types: `OrgOverviewResponse`, `OrgProjectsSummaryResponse`, `OrgProjectSummaryItem`, `OrgMembersActivityResponse`, `OrgMemberActivityItem`, `ProjectOverviewResponse`, `TaskByStatusItem`, `RecentActivityItem`, `ProjectSprintsResponse`, `ProjectSprintItem`, `ProjectTaskTimeSeriesResponse`, `TimeSeriesPeriod`, `TimeSeriesSummary`, `ProjectTeamResponse`, `ProjectTeamMemberItem`
- [x] 1.2 Create `AnalyticsProjectPermissionMiddleware` in `internal/middlewares/analytics.go` — tries `ProjectContext` + `project:read` first, falls back to `OrganizationContext` + `org:statistics`, fetches project separately on fallback path, provides `db.Project` and `db.Organization` to context on both paths

## 2. SQL Queries

- [x] 2.1 Add `GetOrgAnalyticsOverview` query to `query.sql` — counts projects, active sprints (no deleted_at, end_date >= now), org members, and tasks (via sprints in org's projects), filtered by optional startDate/endDate
- [x] 2.2 Add `GetOrgProjectsSummary` query to `query.sql` — per-project: tasksCount, activeSprintsCount, membersCount, lastActivityAt (GREATEST of max task updated_at and max sprint updated_at), with LIMIT/OFFSET pagination, sorted by project created_at DESC
- [x] 2.3 Add `GetOrgMembersActivity` query to `query.sql` — per active org member: name, email, roleName (join org_roles), assignedTasksCount (join task_assignees filtered by optional date range)
- [x] 2.4 Add `GetProjectAnalyticsOverview` query to `query.sql` — sprint counts (total, active, end_date < now), member count, total tasks, tasks grouped by status (JOIN statuses for name), last 10 task_events with user info via task_event_comments join
- [x] 2.5 Add `GetProjectSprintMetrics` query to `query.sql` — per sprint: id, name, start_date, end_date, tasksCount; optional sprintId filter; LIMIT/OFFSET; total count
- [x] 2.6 Add `GetProjectTaskTimeSeries` query to `query.sql` — uses `generate_series(startDate, endDate, interval::interval)` to produce periods; for each period counts tasks with `created_at` in period (created) and tasks with `updated_at` in period AND status not is_default (completed)
- [x] 2.7 Add `GetProjectTeamActivity` query to `query.sql` — per project member: userId, name, email, role name, assignedTasksCount (LEFT JOIN task_assignees with optional date filter so zero-assignment members still appear)
- [x] 2.8 Run `make sqlc` to regenerate `internal/db/` from updated `query.sql`

## 3. Org-Level Endpoints

- [x] 3.1 Create `internal/endpoints/organizations/analytics/overview.go` — GET `/api/v1/organizations/{orgId}/analytics/overview`, middleware: `OrganizationPermissionMiddleware(db.OrgPermissionOrgStatistics)`, query: `GetOrgAnalyticsOverview`, validate startDate/endDate order
- [x] 3.2 Create `internal/endpoints/organizations/analytics/projects.go` — GET `/api/v1/organizations/{orgId}/analytics/projects`, middleware: `OrganizationPermissionMiddleware(db.OrgPermissionOrgStatistics)`, query: `GetOrgProjectsSummary`, validate pagination params (non-negative integers)
- [x] 3.3 Create `internal/endpoints/organizations/analytics/members.go` — GET `/api/v1/organizations/{orgId}/analytics/members`, middleware: `OrganizationPermissionMiddleware(db.OrgPermissionOrgStatistics)`, query: `GetOrgMembersActivity`

## 4. Project-Level Endpoints

- [x] 4.1 Create `internal/endpoints/projects/analytics/overview.go` — GET `/api/v1/organizations/{orgId}/projects/{projectId}/analytics/overview`, middleware: `AnalyticsProjectPermissionMiddleware`, query: `GetProjectAnalyticsOverview`
- [x] 4.2 Create `internal/endpoints/projects/analytics/sprints.go` — GET `/api/v1/organizations/{orgId}/projects/{projectId}/analytics/sprints`, middleware: `AnalyticsProjectPermissionMiddleware`, query: `GetProjectSprintMetrics`, validate pagination and optional sprintId
- [x] 4.3 Create `internal/endpoints/projects/analytics/tasks.go` — GET `/api/v1/organizations/{orgId}/projects/{projectId}/analytics/tasks`, middleware: `AnalyticsProjectPermissionMiddleware`, query: `GetProjectTaskTimeSeries`, validate required startDate/endDate, validate interval enum, reject ranges > 2 years
- [x] 4.4 Create `internal/endpoints/projects/analytics/team.go` — GET `/api/v1/organizations/{orgId}/projects/{projectId}/analytics/team`, middleware: `AnalyticsProjectPermissionMiddleware`, query: `GetProjectTeamActivity`

## 5. Route Registration

- [x] 5.1 Import new analytics packages in `internal/endpoints/base.go` and register all 7 endpoints under `// ── Org Analytics` and `// ── Project Analytics` sections
- [x] 5.2 Build the project (`go build ./...`) and fix any compilation errors
