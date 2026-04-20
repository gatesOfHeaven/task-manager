## 1. Migration

- [x] 1.1 Create `.sql/migrations/000010_status_preferences.up.sql` — create `status_preferences` table with `(id, status_id, org_id, user_id, position)`, check constraint enforcing exactly one of `org_id`/`user_id` is non-null, and unique partial indexes on `(status_id, org_id)` and `(status_id, user_id)`
- [x] 1.2 Add backfill to migration: for each existing org, insert preference rows for all system statuses ordered by `created_at asc`, using `ON CONFLICT DO NOTHING`
- [x] 1.3 Create `.sql/migrations/000010_status_preferences.down.sql` — drop `status_preferences` table

## 2. SQL Queries

- [x] 2.1 Create `.sql/queries/status_preferences.sql` with queries: `SeedOrgSystemPreferences` (insert system statuses for org, ON CONFLICT DO NOTHING), `SeedUserSystemPreferences` (insert system statuses for user, ON CONFLICT DO NOTHING), `InsertStatusPreference` (insert single row with next position), `UpsertStatusPreferences` (used by reorder — accepts batch of status_id + position), `DeleteStatusPreference` (delete by status_id + org_id or user_id), `GetMaxOrgPreferencePosition` (for appending new status at end), `GetMaxUserPreferencePosition`
- [x] 2.2 Update `.sql/queries/statuses.sql`: replace `ListOrgStatuses` query to `JOIN status_preferences sp ON sp.status_id = s.id AND sp.org_id = $1 ORDER BY sp.position ASC`; replace `ListUserStatuses` query to `JOIN status_preferences sp ON sp.status_id = s.id AND sp.user_id = $1 ORDER BY sp.position ASC`
- [x] 2.3 Run `make sqlc` to regenerate `internal/db/`

## 3. Org Creation Seeding

- [x] 3.1 In `internal/endpoints/organizations/create.go`, after the org is inserted, call `SeedOrgSystemPreferences` with the new org's ID

## 4. Org Status Create — Auto-insert Preference

- [x] 4.1 In `internal/endpoints/statuses/org_create.go`, after inserting the status, call `GetMaxOrgPreferencePosition` then `InsertStatusPreference` with `position = max + 1`

## 5. User Status Create — Seed + Auto-insert Preference

- [x] 5.1 In `internal/endpoints/statuses/user_create.go`, after inserting the status, call `SeedUserSystemPreferences` (ON CONFLICT DO NOTHING seeds missing system statuses), then `GetMaxUserPreferencePosition` and `InsertStatusPreference` for the new status

## 6. Modified Delete Endpoints

- [x] 6.1 In `internal/endpoints/statuses/org_delete.go`, change system status handling: instead of returning 403, call `DeleteStatusPreference` for the org; return 404 if no preference row existed
- [x] 6.2 In `internal/endpoints/statuses/user_delete.go`, same change: call `DeleteStatusPreference` for the user; return 404 if no preference row existed

## 7. Reorder Endpoints

- [x] 7.1 Create `internal/endpoints/statuses/org_reorder.go` — PUT `/api/v1/organizations/{orgId}/statuses/reorder`, body `{ "ordered_ids": [...] }`, validate all org-owned statuses are included, validate no foreign IDs, call `UpsertStatusPreferences` atomically, delete preference rows for system statuses omitted from the list
- [x] 7.2 Create `internal/endpoints/statuses/user_reorder.go` — PUT `/api/v1/users/me/statuses/reorder`, same logic scoped to user

## 8. Router Registration

- [x] 8.1 In `internal/endpoints/base.go`, register `OrgReorderStatusesEndpoint` with `OrganizationPermissionMiddleware(db.OrgPermissionOrgManageStatus)` and `UserReorderStatusesEndpoint` with `AuthInDBMiddleware`

## 9. Verification

- [x] 9.1 Run `go build ./...` and confirm no compilation errors
