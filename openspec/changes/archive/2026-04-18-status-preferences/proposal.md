## Why

Statuses currently have no ordering control and system statuses cannot be hidden per org or user — every org sees the same system statuses in creation order with no way to customize. A `status_preferences` table gives each org and user explicit control over which statuses are visible and in what order.

## What Changes

- Add a `status_preferences` table that stores `(status_id, org_id/user_id, position)` — presence means visible and ordered, absence means hidden
- Seed preferences for all system statuses on org creation
- Auto-insert a preference row when an org or user creates a new status
- Change list queries to `JOIN status_preferences` ordered by `position` (strict: only rows in preferences are returned)
- Change delete behavior for system statuses: instead of returning 403, remove the preference row (hiding it for that org/user)
- Add a reorder endpoint (`PUT`) that upserts the full ordered list atomically

## Capabilities

### New Capabilities

- `status-preferences`: Separate preferences table controlling visibility and ordering of statuses per org and per user — presence of a row = visible, absence = hidden (strict mode)
- `status-reorder`: Reorder endpoint for org statuses and user statuses that accepts an ordered list of status IDs and upserts preferences atomically; statuses omitted from the list become hidden

### Modified Capabilities

- `org-statuses`: List query changes to JOIN status_preferences (ordered by position); delete behavior for system statuses changes from 403 to removing the preference row
- `user-statuses`: Same list and delete behavior changes as org-statuses, scoped to user_id

## Impact

- **New files**: `.sql/migrations/000010_status_preferences.up/down.sql`, `.sql/queries/status_preferences.sql`, `internal/db/status_preferences.sql.go` (generated), `internal/endpoints/statuses/org_reorder.go`, `internal/endpoints/statuses/user_reorder.go`
- **Modified files**: `.sql/queries/statuses.sql` (list queries), `internal/endpoints/statuses/org_list.go`, `internal/endpoints/statuses/user_list.go`, `internal/endpoints/statuses/org_delete.go`, `internal/endpoints/statuses/user_delete.go`, `internal/endpoints/organizations/create.go` (seed on org creation), `internal/endpoints/base.go` (register reorder endpoints)
- **No breaking changes** — list responses maintain same shape, just different ordering and contents
