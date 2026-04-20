## Context

The `sprints` table and all necessary DB queries (`CreateSprint`, `GetSprintByID`, `ListSprintsByProject`, `ListActiveSprintsByProject`, `UpdateSprint`, `DeleteSprint`) are already generated in `internal/db/sprints.sql.go`. The `project:manage_sprints` permission enum value exists. The existing sprint-tasks endpoints (`projects/sprints/tasks/`) already call `GetSprintByID`, establishing the pattern. The only missing layer is the HTTP endpoints for sprints themselves.

## Goals / Non-Goals

**Goals:**
- Expose full CRUD for sprints via REST endpoints following existing project-scoped patterns
- Enforce no overlapping sprints within a project at the application layer
- Support filtering to active sprints via `?active=true` query param

**Non-Goals:**
- Sprint reordering or drag-and-drop ordering
- Bulk sprint operations
- Sprint status tracking (active/planned/completed as an explicit field)
- Any frontend changes

## Decisions

**Overlap check at application layer, not DB constraint**
A partial-overlap exclusion constraint in Postgres requires an `EXCLUDE USING gist` on a `tstzrange` column, which requires schema migration changes and the `btree_gist` extension. Instead, we add a `CheckSprintOverlap` sqlc query that runs a count check before insert/update. This is simpler, consistent with how other business rules are enforced in this codebase, and still runs in the same transaction.

Overlap condition: two sprints `[A_start, A_end)` and `[B_start, B_end)` overlap when `A_start < B_end AND A_end > B_start`.

For update, the query excludes the sprint being updated (pass its own ID) to avoid false positives when only changing name/description.

**`?active=true` query param for list**
Rather than a separate `/active` sub-route, a query param on the list endpoint keeps the API surface flat and consistent with REST conventions. The `ListActiveSprintsByProject` query (already generated) is used when the param is present and truthy.

**Permission mapping**
- `List`, `Get` → `ProjectPermissionProjectRead` (read-only, same as listing tasks)
- `Create`, `Update`, `Delete` → `ProjectPermissionProjectManageSprints` (existing enum value)

**New SQL query placement**
`CheckSprintOverlap` goes into `.sql/queries/sprints.sql` alongside existing sprint queries. This requires running `make sqlc` to regenerate `internal/db/sprints.sql.go`.

**Schema location**
`internal/resources/schemas/sprint.go` — body structs (`CreateSprintBody`, `UpdateSprintBody`) and response struct (`SprintResponse`), following the pattern of `task.go`, `tag.go`, `status.go`.

## Risks / Trade-offs

- **Race condition on overlap check**: Two concurrent requests could both pass the overlap check before either commits. Mitigation: acceptable for now — sprint creation is a low-frequency, human-initiated action. A DB-level constraint can be added later if needed.
- **`start_date >= end_date` not caught by overlap query**: The overlap check won't catch a sprint with equal or inverted dates. Mitigation: validate `start_date < end_date` explicitly in the endpoint handler before running the overlap query.
