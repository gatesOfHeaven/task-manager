## Context

The codebase has a full org/project/member/role system with middleware-based permission checks. DB access is via sqlc-generated queries (read-only generated files). Endpoints follow a typed generic pattern: `httplib.Request[PathParams, QueryParams, Body, None]` → `httplib.Response[T]`. Permissions are enforced either at route registration via middleware (e.g. `RequireProjectPermission`) or inside handlers for contextual checks.

The `tasks` table links to `sprints` (nullable) and `statuses` (NOT NULL). Statuses and tags are currently org-scoped only, which conflicts with standalone tasks that have no org context.

## Goals / Non-Goals

**Goals:**
- Expose full CRUD for sprints, statuses, tags, tasks, task assignees, task tags
- Support tasks that exist independently of any sprint/project/org
- Ensure every task always has a valid status (enforce NOT NULL constraint)
- Consistent permission model: project-scoped when task has a sprint, auth-only when it doesn't
- Seed default statuses on user registration and org creation so first task creation always succeeds

**Non-Goals:**
- Real-time updates / WebSocket task events
- Bulk task operations (batch create/update)
- Task history / audit log
- Search across tasks

## Decisions

### 1. Tasks are top-level resources, not nested under sprints

**Decision**: `POST /api/v1/tasks`, not `POST /api/v1/.../sprints/{id}/tasks`

**Rationale**: The `sprint` field on tasks is nullable by design — tasks can exist without a sprint (personal backlog). Nesting under sprint would make standalone tasks awkward (requiring a fake "no sprint" path) and force double-lookup on every task operation.

**Alternative considered**: Flat under project with `?sprint=` query param. Rejected because tasks also have no mandatory project — they're truly free-floating until assigned a sprint.

### 2. Permission model: conditional in-handler checks

**Decision**: Register all task endpoints with only `RequireAuth` middleware. Inside each handler, after loading the task, check if `task.sprint` is set. If yes, resolve sprint → project → caller's project role → assert required `TaskPermission`. If no sprint, pass (any authenticated user can manage their own tasks).

**Rationale**: The existing middleware pattern (`RequireProjectPermission`) assumes a project ID is always in the path. Tasks don't carry a project ID in the URL, so middleware can't make the call. Moving the check into the handler is the only way to make it conditional.

**Alternative considered**: Always require a project ID in the task URL. Rejected because it breaks the standalone task use case.

### 3. Status ownership: nullable FK + CHECK constraint (Option A)

**Decision**: Make `statuses.organization` nullable, add `statuses.user_id` nullable, add CHECK `(organization IS NOT NULL AND user_id IS NULL) OR (organization IS NULL AND user_id IS NOT NULL)`. Same for `tags`.

**Rationale**: Keeps statuses and tags in a single table, single set of queries, single API surface. Avoids parallel tables and the cognitive overhead of routing between them.

**Alternative considered**: Separate `user_statuses` / `user_tags` tables. Rejected — doubles the schema complexity for the same query shape.

### 4. Seed default statuses at registration and org creation

**Decision**: Inside the existing registration transaction (`register.go`) and org creation handler (`organizations/create.go`), after the primary record is created, insert 3 statuses: "Backlog", "In Progress", "Done".

**Rationale**: `tasks.status` is NOT NULL. Without pre-seeded statuses, the very first task creation would fail. Seeding at creation time is the simplest guarantee — no lazy-init logic needed.

**Alternative considered**: A system-level "default" status not owned by any user/org. Rejected — it creates a special case in the ownership model.

### 5. `GET /api/v1/tasks` returns caller's tasks (created + assigned, merged)

**Decision**: Add a new SQL query `ListMyTasks(user_id)` using `UNION` to merge tasks created by the user and tasks assigned to the user, deduplicated by task ID.

**Rationale**: Two separate queries + Go-level dedup is messier and can produce inconsistent ordering. A single SQL `UNION` handles dedup and ordering in one round-trip.

### 6. Sprints remain project-nested

**Decision**: Sprint endpoints live under `/api/v1/organizations/{orgId}/projects/{projectId}/sprints`.

**Rationale**: Sprints always belong to a project (NOT NULL FK in schema). The project nesting is accurate and makes permission enforcement via existing `RequireProjectPermission` middleware clean with no in-handler fallback needed.

### 7. Status/tag endpoint shape

**Decision**:
- Org-scoped: existing pattern `/organizations/{orgId}/statuses` (and `/tags`)
- User-scoped: new top-level `/statuses` and `/tags` (returns caller's personal statuses/tags)
- Shared get/update/delete: `/statuses/{statusId}` and `/tags/{tagId}` — handler verifies caller owns the resource (creator or org member)

## Risks / Trade-offs

- **Two-lookup permission check on tasks**: Every task mutation requires loading the task, then possibly loading the sprint to get the project ID, then checking the project role. This is 2-3 DB round-trips before the actual operation. Mitigation: acceptable at this scale; can be optimized with a JOIN query later if needed.

- **Migration on live statuses/tags tables**: Making `organization` nullable is a safe ALTER (no data loss, existing rows keep their org value). The CHECK constraint needs validation — existing rows satisfy it since `user_id` will be NULL for all existing rows after the migration. Mitigation: test migration on staging first; include both `.up.sql` and `.down.sql`.

- **sqlc regeneration changes generated files**: `statuses.sql.go` and `tags.sql.go` are marked "DO NOT EDIT" but will be replaced by `sqlc generate`. Mitigation: always regenerate rather than hand-editing; keep the `.sql` query files as the source of truth.

- **Status cross-org validation**: Nothing prevents a task in Project A (Org 1) from referencing a status belonging to Org 2. The DB FK only checks that the status exists, not that it belongs to the right org. Mitigation: add application-level validation in the create/update task handlers — if task has a sprint, verify `status.organization == sprint.project.organization`.

## Migration Plan

1. Write `000007_user_scoped_statuses_tags.up.sql` — ALTER statuses and tags tables
2. Write `000007_user_scoped_statuses_tags.down.sql` — reverse the ALTER
3. Update `.sql/queries/statuses.sql` and `tags.sql` with new user-scoped queries + `ListMyTasks` in `tasks.sql`
4. Run `sqlc generate` to regenerate Go DB files
5. Implement endpoints and schema types
6. Update `register.go` and `organizations/create.go` to seed statuses
7. Register all new endpoints in `base.go`

**Rollback**: Run the `.down.sql` migration. New endpoints return 404 once unregistered.

## Open Questions

- Should `PATCH /tasks/{taskId}/status` be exposed as a distinct shortcut endpoint, or is `PUT /tasks/{taskId}` sufficient? (The DB has `UpdateTaskStatus` as a separate query, suggesting this was intended.)
- Should listing tasks support additional filters (`?status=`, `?sprint=`) beyond the default "my tasks"?
