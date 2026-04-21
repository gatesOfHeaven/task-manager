## Why

The application has no way for org managers or project leads to see how their teams are performing — no task throughput, no sprint counts, no member workload visibility. This change adds read-only analytics endpoints so dashboards can surface that data.

## What Changes

- 3 new org-level analytics endpoints (overview, projects summary, member activity) gated by `org:statistics` permission
- 4 new project-level analytics endpoints (overview, sprint metrics, task time-series, team activity) gated by `project:read` OR `org:statistics`
- New `AnalyticsProjectPermissionMiddleware` supporting the OR-permission pattern (org:statistics holders can access project analytics without project membership)
- New analytics SQL queries added to `query.sql` and regenerated with sqlc
- New response schemas in `internal/resources/schemas/analytics.go`

**Simplifications from original spec (agreed during design exploration):**
- All "completion" fields dropped (`completedTasksCount`, `completionRate`, `openTasksCount`, `inProgressTasksCount`) — statuses are org-defined with no "done" category in the schema
- Project Overview uses `tasksByStatus` (counts grouped by each status) as the honest breakdown
- Sprint metrics: counts only, no burndown/burnup arrays or velocity
- Task time-series: "completed" = tasks moved to a non-default status in the period
- `lastActivityAt` = max(tasks.updated_at, sprints.updated_at) per project

## Capabilities

### New Capabilities
- `org-analytics`: Org-level aggregates — project count, sprint count, member count, task count, per-project breakdown, per-member task assignment count
- `project-analytics`: Project-level analytics — sprint counts, tasks-by-status breakdown, recent activity feed, sprint task counts, task creation/completion time-series, per-member task assignment counts

### Modified Capabilities

(none)

## Impact

- `internal/endpoints/organizations/analytics/` — 3 new endpoint files
- `internal/endpoints/projects/analytics/` — 4 new endpoint files
- `internal/endpoints/base.go` — 7 new route registrations
- `internal/middlewares/` — new `AnalyticsProjectPermissionMiddleware`
- `internal/resources/schemas/analytics.go` — new response types
- `query.sql` + `internal/db/` — new analytics queries (sqlc regeneration required)
- No schema migrations needed (queries are read-only aggregations over existing tables)
