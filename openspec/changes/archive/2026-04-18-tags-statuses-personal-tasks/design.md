## Context

Tags and statuses exist in the DB schema but have no API. Both were originally org-only. The change introduces dual ownership (org or user) for both resources and adds personal tasks (tasks not tied to any sprint or org). The status model gains a third tier: system defaults seeded in migration, always available to everyone.

Current state:
- `tags.organization_id NOT NULL` — can only belong to an org
- `statuses.organization NOT NULL`, `statuses.created_by NOT NULL` — can only belong to an org
- Tasks API only exists under `/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks`
- No way to create or manage personal tasks

## Goals / Non-Goals

**Goals:**
- Make `organization_id` on `tags` and `organization` on `statuses` nullable via migration
- Enforce mutual-exclusivity of owners via DB CHECK constraints
- Seed 3 system statuses (Opened, In Progress, Done) in migration
- Expose CRUD APIs for org tags, user tags, org statuses, user statuses
- Expose a system statuses read endpoint (no auth required)
- Expose personal task CRUD at `/api/v1/users/me/tasks`
- Validate status ownership at app level when creating/updating tasks

**Non-Goals:**
- Sharing user-owned tags or statuses across org members
- Migrating existing data (no rows exist yet for tags/statuses)
- Tag assignment to tasks (task_tags table exists; this change does not expose that API)
- Task filtering, pagination, or search on the personal tasks list

## Decisions

### D1: Dual ownership via nullable FKs + CHECK constraint

Both tables get nullable `organization_id`/`organization` and nullable `user_id`/`created_by`, with a CHECK ensuring exactly one is set (except system statuses where both are null and `is_default = true`).

Alternative considered: polymorphic `owner_type` + `owner_id` column pair. Rejected — no FK enforcement at DB level, harder to query, no type safety.

### D2: System statuses seeded in migration, not configurable via API

Three default statuses (Opened, In Progress, Done) are inserted in migration 000007 with `is_default = true`, `organization = NULL`, `created_by = NULL`. No create/update/delete API is exposed for them.

Alternative: a separate `system_statuses` table. Rejected — unnecessary indirection; a boolean flag on the existing table is sufficient and keeps the `task.status` FK simple.

### D3: Status validity enforced at app layer, not DB layer

A DB CHECK or FK constraint cannot efficiently verify that a sprint task's status belongs to the same org (requires joining tasks → sprints → projects → orgs). Validation runs in the create/update task endpoints instead.

Rule:
- Sprint task → status must be `is_default = true` OR `status.organization = sprint.project.organization`
- Personal task → status must be `is_default = true` OR `status.created_by = task.created_by`

### D4: Personal task list returns all tasks created_by OR assigned_to user

`GET /api/v1/users/me/tasks` uses a UNION or OR-joined query across `tasks` and `task_assignees`. Includes sprint tasks (sprint IS NOT NULL) and personal tasks (sprint IS NULL). No filtering by default.

### D5: Route structure — separate /me paths for personal resources

Personal tags, statuses, and tasks live under `/api/v1/users/me/...`. Org resources live under `/api/v1/organizations/{orgId}/...`. This matches the existing `/api/v1/users/me` pattern and keeps middleware chains clean: personal routes use `AuthInDBMiddleware`, org routes use `OrganizationPermissionMiddleware`.

### D6: Tag permissions use task:manage_tags project permission

Org tags are tied to the task management workflow. Creating/updating/deleting org tags requires `task:manage_tags` on the project role. Listing org tags only requires org membership (`org:read`). Personal tags require only auth.

### D7: Org statuses require org membership only (no special permission)

Statuses are workflow configuration at org level, not tied to a specific project permission. Any org member can create/manage org statuses. This keeps status management accessible without requiring a project role.

## Risks / Trade-offs

- **Stale status references**: If a user-owned status is deleted (soft) and a personal task still references it, the task's status FK points to a soft-deleted row. Mitigation: `on delete restrict` on the FK prevents hard deletes; soft deletes are safe since the row still exists.
- **No pagination on personal tasks list**: Could be a problem if a user has thousands of tasks. Mitigation: acceptable for now; pagination can be added later without breaking the contract.
- **System statuses are immutable post-seed**: If names need to change, a new migration is required. Mitigation: names are generic enough (Opened, In Progress, Done) to be stable.

## Migration Plan

1. Apply migration 000007 (alter tables + seed)
2. Run `make sqlc` to regenerate `internal/db`
3. Deploy new endpoints

Rollback: migration 000007 down drops the added columns and seeded rows. No data loss risk since tags/statuses/personal-tasks have no existing rows.

## Open Questions

- Should `GET /api/v1/organizations/{orgId}/statuses` include system defaults in the response? (Current decision: yes — clients get a single call for all usable statuses.)
- Should `GET /api/v1/users/me/statuses` also include org statuses for orgs the user belongs to? (Current decision: no — org statuses are fetched via the org endpoint.)
