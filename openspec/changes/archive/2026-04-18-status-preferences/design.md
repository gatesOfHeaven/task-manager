## Context

Status list endpoints currently return statuses ordered by `is_default desc, created_at asc` with no org/user control over ordering or visibility. System statuses cannot be hidden — orgs that want to exclude them receive a 403 if they attempt deletion. The `statuses` table has no position or ordering column.

## Goals / Non-Goals

**Goals:**
- Add a `status_preferences` table as the source of truth for ordering and visibility per org/user
- Strict mode: only statuses with a preference row are returned in list responses
- Allow orgs/users to hide system statuses by removing the preference row
- Add a reorder endpoint that atomically upserts all preference rows
- Seed system status preferences on org creation

**Non-Goals:**
- Real-time collaborative ordering or conflict resolution
- Drag-and-drop or fractional indexing (sequential integers are sufficient for status counts)
- Reordering system statuses globally (only per-org/user preferences)
- Any frontend changes

## Decisions

**Separate preferences table over a position column on statuses**
Adding a `position` column to `statuses` would require either a global position (meaningless across orgs) or making it nullable and per-scope (awkward). A separate table is the right model: statuses remain a global definition table; preferences are a per-org/user overlay.

**Strict mode: absence of row = hidden**
The alternative (fallback-visible: statuses not in preferences appear at the end) would make the reorder endpoint unable to control visibility, requiring a separate hide/show mechanism. Strict mode keeps the model simple: the preference list IS the status list. Trade-off: new system statuses added globally require a migration to seed preferences for existing orgs.

**Reorder endpoint takes a full ordered list of IDs**
Alternative: individual move endpoints (`POST /{id}/move`). Full-list reorder is simpler, idempotent, and fits the use case (status ordering is managed in bulk via settings UI, not item-by-item drag-and-drop). The server assigns positions `0, 1, 2, ...` from the submitted order.

**System status "delete" for org removes preference row (no soft-delete)**
There is no `deleted_at` concept for preferences — the row either exists or doesn't. Removing the preference row hides the system status for that org without touching the global `statuses` table. Org-owned status deletion continues to soft-delete the `statuses` row (which cascades to remove the preference row via `ON DELETE CASCADE`).

**Seed preferences on org creation, not lazily**
Lazy seeding (seed on first list call if preferences are empty) introduces a race condition and complicates the list query. Seeding at org creation time is a clear single point of responsibility. A migration will also backfill preferences for existing orgs.

**No preferences for user statuses created_by seeding at user creation**
Users are global and not created via an endpoint in this codebase (they come from auth). Instead, user preferences are seeded lazily on first status creation: when a user creates their first personal status, also insert preference rows for all system statuses they don't already have.

## Risks / Trade-offs

- **New system status added globally**: existing orgs won't see it (strict mode). Mitigation: document that adding a system status requires a migration to seed preferences for all existing orgs.
- **Race condition on seeding**: two concurrent org-creation requests could double-insert preference rows. Mitigation: unique partial index on `(status_id, org_id)` — use `INSERT ... ON CONFLICT DO NOTHING`.
- **Position gaps after reorder**: if client sends a subset of IDs, remaining statuses are hidden. Mitigation: reorder endpoint validates that all org-owned statuses are included (system statuses can be omitted to hide them, but org-owned ones cannot be omitted without explicit delete).

## Migration Plan

1. Create migration `000010_status_preferences.up.sql`: create `status_preferences` table with unique partial indexes
2. Backfill: for each existing org, insert preference rows for all system statuses (position = system status `created_at` order)
3. Deploy: list queries change to JOIN — no data is lost since all system statuses are seeded
4. Rollback: drop `status_preferences` table; revert list queries to original (statuses table unchanged)
