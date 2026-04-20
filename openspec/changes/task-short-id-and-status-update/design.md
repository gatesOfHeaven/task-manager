## Context

Tasks are currently identified only by UUID, which is unreadable in conversation and tooling. The existing `UpdateTask` endpoint requires `task:update` role permission, which prevents assignees and creators from updating their own task's status without an admin granting them the full permission.

The system uses sqlc-generated queries from `.sql/queries/`, a fasthttp-based custom HTTP framework, and a middleware chain that resolves typed context values (org, project, role, user) before the endpoint handler runs. Project context (`db.Project`) is already available in all sprint task endpoint handlers via `httplib.Resolve[db.Project](req.Ctx)`.

## Goals / Non-Goals

**Goals:**
- Human-readable, project-scoped task identifiers surfaced in all sprint task responses
- Project `code` field with strict format validation (2–10 uppercase letters, unique per org)
- Atomic, race-free task number generation using a counter on the projects row
- A dedicated status update endpoint with ownership-based permission checks

**Non-Goals:**
- Personal task short IDs (out of scope by design decision)
- Changing the code after project creation
- Backfilling short IDs for existing projects/tasks (DB will be wiped)
- Status update endpoint for personal tasks

## Decisions

### Decision 1: Store `task_number` (integer) not full `shortId` string

**Chosen**: `tasks.task_number INT` + reconstruct `shortId` in the handler as `project.code + "-" + task_number`.

**Rejected**: Storing `"EXF-1"` as a text column on tasks.

**Why**: Normalizing avoids duplication — `code` already lives on `projects`. If the prefix were ever used in a join or filter, an integer column is more efficient. Since `project` is already resolved in context for all sprint task handlers, reconstruction costs nothing.

### Decision 2: Atomic counter via `UPDATE projects SET task_counter = task_counter + 1`

**Chosen**: `UPDATE projects SET task_counter = task_counter + 1 WHERE id = $1 RETURNING task_counter` inside the same transaction as `INSERT INTO tasks`.

**Rejected**: `SELECT COUNT(*) + 1`, application-level sequence, or a separate `project_task_counters` table.

**Why**: The `UPDATE ... RETURNING` pattern is atomic in PostgreSQL — concurrent inserts will serialize on the projects row, guaranteeing unique sequential numbers with no gaps under normal operation. No extra table, no extra round trip.

### Decision 3: Permission check for status update inside the handler, not middleware

**Chosen**: Register the status update route with `ProjectPermissionMiddleware(project:read)` only (to resolve project/role context), then check creator/assignee/role permission inside the handler after fetching the task.

**Rejected**: A new `TaskOwnerOrPermissionMiddleware` that fetches the task in middleware and injects it.

**Why**: Creator and assignee checks require the task to be fetched first. Doing this in middleware would require the handler to re-read the task from context (two fetches) or skip its own fetch (fragile coupling). Since this ownership pattern is unique to this one endpoint, it doesn't justify a new reusable middleware. Keeping it in the handler is honest and explicit.

### Decision 4: Code uniqueness scoped per organization

**Chosen**: `UNIQUE(organization, code)` constraint on `projects`.

**Rejected**: Globally unique code across all organizations.

**Why**: Two organizations should be independent tenants. A code conflict in one org should not affect another. Jira uses workspace-scoped codes for the same reason.

### Decision 5: Uppercase validation done inline in handler, not via custom validator tag

**Chosen**: Check `code == strings.ToUpper(code)` and `len([]rune(code))` in the `CreateProjectEndpoint` handler after struct validation.

**Rejected**: Registering a custom `uppercase` validator tag with the validator library.

**Why**: This is the only field needing this constraint. Adding a custom validator requires modifying the validator initialization, which is a cross-cutting concern for a single-field rule. Inline check is self-contained and consistent with how other one-off validations (date parsing, UUID parsing) are handled in this codebase.

## Risks / Trade-offs

- **Counter gaps on rollback**: If a task creation transaction rolls back after incrementing `task_counter`, that number is lost, creating a gap (e.g., EXF-1, EXF-3). This is acceptable — Jira has the same behavior and gaps don't affect correctness.
- **Code field is immutable**: No update path for `code` is provided. If a user sets a wrong code, they must delete and recreate the project. Acceptable at this stage; migration complexity would be high (all task shortIds would change).
- **`task_number` NULL for personal tasks**: The `TaskResponse.ShortId` field will be an empty string for personal tasks. Frontend must handle this gracefully.

## Migration Plan

1. Apply migration `000014_task_short_id.up.sql`: adds `code` and `task_counter` to `projects`, adds `task_number` to `tasks`
2. User manually deletes existing projects and tasks (not in production)
3. Run `make sqlc` to regenerate `internal/db` from updated queries
4. Deploy updated API

Rollback: apply `000014_task_short_id.down.sql` which drops the new columns and constraint.
