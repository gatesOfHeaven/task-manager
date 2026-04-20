## Why

Tasks, projects, and users need flexible categorization (tags) and workflow state (statuses). Currently neither resource has an API, and both are org-only in the schema. Adding personal ownership unlocks solo task workflows independent of any organization.

## What Changes

- **Migration 000007**: alter `tags` (make `organization_id` nullable, add `user_id`), alter `statuses` (make `organization` and `created_by` nullable, add `is_default`), seed 3 system statuses (Opened, In Progress, Done)
- **Tags API**: full CRUD for org-level tags and user-personal tags
- **Statuses API**: full CRUD for org-level and user-personal statuses, plus a public endpoint returning system defaults
- **Personal Tasks API**: create, list, update, and delete tasks outside of any sprint/org context
- Status validity enforcement at app layer: sprint tasks accept system or same-org statuses; personal tasks accept system or user-owned statuses

## Capabilities

### New Capabilities

- `org-tags`: CRUD for tags scoped to an organization; visible to all org members
- `user-tags`: CRUD for tags scoped to a user; visible only to that user
- `org-statuses`: CRUD for custom statuses scoped to an organization
- `user-statuses`: CRUD for custom statuses scoped to a user; system defaults always included in responses
- `personal-tasks`: create/list/update/delete tasks with no sprint or org; list returns all tasks created by or assigned to the user

### Modified Capabilities

- `sprint-task-create`: status validation now rejects statuses not belonging to the task's org or the system defaults
- `sprint-task-update`: same status validation constraint added

## Impact

- `.sql/migrations/`: new migration 000007
- `.sql/schema.sql`: updated tags and statuses table definitions
- `.sql/queries/`: new query files for tags, statuses, personal tasks
- `internal/db/`: regenerated via `make sqlc`
- `internal/endpoints/`: new packages for tags, statuses, personal tasks
- `internal/endpoints/base.go`: new route registrations
- `internal/resources/schemas/`: new schema files for tags, statuses, personal tasks
- `internal/endpoints/projects/sprints/tasks/create.go` and `update.go`: status validation logic added
