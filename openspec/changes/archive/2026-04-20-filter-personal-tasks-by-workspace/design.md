## Context

`tasks.sprint` is `NULL` for personal tasks and a sprint UUID for org tasks — this is already the structural boundary between the two workspaces. `ListMyTasks` currently omits this filter, so assigned org tasks leak into the personal list.

## Goals / Non-Goals

**Goals:**
- Personal task list returns only tasks where `sprint IS NULL`

**Non-Goals:**
- No changes to org/sprint task endpoints
- No new columns, tables, or migrations
- No changes to how personal tasks are created

## Decisions

**Add `t.sprint IS NULL` to `ListMyTasks`.**  
`sprint IS NULL` is already the implicit contract for personal tasks (`CreatePersonalTask` never sets `sprint`). Adding it as an explicit filter is the minimal, correct fix with no side effects.

**No migration needed.**  
The data model already separates the two workspaces. This is a query fix, not a schema change.

## Risks / Trade-offs

- Users who were assigned to org sprint tasks will no longer see those in their personal list — this is the intended behavior, not a regression.
