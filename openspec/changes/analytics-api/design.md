## Context

The task manager backend uses a typed endpoint system (`httplib.Endpoint[P,Q,B,H,R]`), sqlc-generated queries, and a middleware chain that loads context (org, project, user, role) into the request via `httplib.Provide`. Analytics is read-only and crosses both the org and project scopes.

Current state: zero analytics queries exist. All data needed (tasks, sprints, members, assignments, statuses) is in Postgres and accessible through existing tables.

## Goals / Non-Goals

**Goals:**
- 7 new read-only endpoints matching the simplified Analytics API spec
- One optimized SQL query per endpoint (aggregations in Postgres, not in Go)
- Correct permission enforcement: org:statistics OR project:read for project-level endpoints
- Date-range filtering pushed into SQL WHERE clauses

**Non-Goals:**
- Caching / materialized views (queries run on demand)
- Completion-rate analytics (no "done" status category exists in schema)
- Burndown/burnup charts
- Real-time or streaming updates

## Decisions

### 1. New `AnalyticsProjectPermissionMiddleware`

**Problem:** Existing `ProjectPermissionMiddleware` calls `ProjectContext(userID, projectID, orgID)` which requires the user to be a project member. Org:statistics holders may not be project members.

**Decision:** New middleware that first attempts `ProjectContext`; if the user is a project member with `project:read`, proceed. If not, fall back to `OrganizationContext` and check `org:statistics`. On success via either path, provide the `db.Project` and `db.Organization` to the context.

```
request
  └─ try ProjectContext(user, project, org)
       ├─ success + has project:read  → provide Project + Org, continue
       └─ fail
            └─ try OrganizationContext(user, org)
                 ├─ success + has org:statistics → fetch Project separately, provide both, continue
                 └─ fail → 403
```

The project is fetched separately in the fallback path to provide `db.Project` to the handler regardless of which permission path was taken.

### 2. All analytics SQL as new named queries in `query.sql`

Each endpoint gets one named query (`:one` or `:many`). Aggregations — COUNT, GROUP BY status, generate_series for time-series — are done in Postgres. Go handlers only map rows to response structs.

Date filtering uses optional `pgtype.Timestamptz` parameters: `AND ($n::timestamptz IS NULL OR col >= $n)` pattern so optional dates work without query branching.

### 3. Time-series "completed" definition

No "done" status category exists. **Decision:** a task counts as "completed in period X" if its `updated_at` falls in period X AND its current status is not the org's default status (`is_default = true`). This is a pragmatic proxy computable from existing data.

### 4. `lastActivityAt` for org projects summary

`lastActivityAt = GREATEST(MAX(t.updated_at), MAX(s.updated_at))` over a project's tasks and sprints. Computed in the projects summary query as a subquery or lateral join.

### 5. Response schemas in a single new file

All analytics response types go in `internal/resources/schemas/analytics.go`. No new domain model changes — all types are view-only aggregates.

### 6. Endpoint directory structure

```
internal/endpoints/organizations/analytics/
  overview.go
  projects.go
  members.go

internal/endpoints/projects/analytics/
  overview.go
  sprints.go
  tasks.go
  team.go
```

Registered in `internal/endpoints/base.go` under new `// ── Analytics` sections.

## Risks / Trade-offs

- **Query performance on large orgs**: The org overview query aggregates across all projects' tasks. For orgs with many projects/tasks this could be slow. Mitigation: add an index on `tasks.sprint` → `sprints.project` if not present; accept the limitation for v1 (no caching in scope).
- **"Completed" proxy is approximate**: Tasks updated in a period but still in default status won't count. Tasks moved to a non-default status then moved back also won't count correctly. Acceptable for v1 trend charts.
- **generate_series for time-series**: Postgres `generate_series` is used to fill gaps in the time-series (periods with zero tasks still appear). This requires passing start/end dates and interval as params — sqlc handles this fine with raw SQL.
- **OR-permission middleware complexity**: The fallback logic adds a second DB call in the org:statistics path (fetch project separately). This is one extra query per request for that user type — acceptable.
