## Why

Sprints are a core planning entity in the data model and permission system, but there are no HTTP endpoints to manage them. Project members currently have no way to create, view, update, or delete sprints via the API — only tasks within a sprint can be managed.

## What Changes

- Add 5 new REST endpoints for sprint CRUD under `/api/v1/organizations/{orgId}/projects/{projectId}/sprints`
- Add a `CheckSprintOverlap` SQL query to enforce non-overlapping sprints within a project
- Add request/response schemas for sprint resources
- Wire new endpoints into the router with appropriate permission middleware
- Support `?active=true` query param on list to filter to currently active sprints

## Capabilities

### New Capabilities

- `sprint-crud`: Full CRUD for sprints within a project — create, list (all or active), get by ID, update, delete — with overlap validation enforcing no two sprints in the same project share date ranges.

### Modified Capabilities

<!-- none -->

## Impact

- **New files**: `internal/endpoints/projects/sprints/{create,list,get,update,delete}.go`, `internal/resources/schemas/sprint.go`
- **Modified files**: `.sql/queries/sprints.sql`, `internal/db/sprints.sql.go` (regenerated), `internal/endpoints/base.go`
- **Permissions**: Create/Update/Delete require `project:manage_sprints`; List/Get require `project:read`
- **No breaking changes** — additive only
