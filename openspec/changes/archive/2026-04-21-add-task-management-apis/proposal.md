## Why

The task manager has a full project/sprint/member system but no task-layer APIs exposed. Users cannot create, assign, or track tasks through the API — the core Jira-like functionality is missing. This change delivers the complete task management surface.

## What Changes

- **DB migration**: Make `statuses.organization` and `tags.organization_id` nullable; add `user_id` column to both tables with a CHECK constraint ensuring exactly one of (org, user) is set
- **Seed default statuses on registration**: When a user registers, create 3 user-scoped statuses: "Backlog", "In Progress", "Done"
- **Seed default statuses on org creation**: Same 3 statuses seeded as org-scoped defaults
- New SQL queries: `CreateUserStatus`, `ListStatusesByUser`, `CreateUserTag`, `ListTagsByUser`, `ListMyTasks` (UNION of created-by + assigned-to)
- New `sqlc generate` output for updated `statuses.sql.go` and `tags.sql.go`
- New endpoints for: sprints, statuses (org + user scoped), tags (org + user scoped), tasks (top-level), task assignees, task tags
- In-handler permission checks for tasks: if task has a sprint, resolve sprint → project and verify caller's `TaskPermission`; if no sprint, only `RequireAuth`

## Capabilities

### New Capabilities

- `sprint-management`: Full CRUD for sprints scoped under a project, guarded by `project:manage_sprints`
- `status-management`: CRUD for statuses at both org-scope and user-scope; default statuses seeded on user/org creation
- `tag-management`: CRUD for tags at both org-scope and user-scope
- `task-crud`: Top-level task resource (no forced sprint/project nesting); create, read, update, delete, list (my tasks = created + assigned), patch status shortcut
- `task-assignees`: Assign/unassign users to tasks, list assignees; guarded by `task:assign`
- `task-tags`: Add/remove/list tags on tasks; guarded by `task:manage_tags`
- `task-subtasks`: List subtasks of a task via `GET /tasks/{taskId}/subtasks`

### Modified Capabilities

- `user-registration`: Seed 3 default user-scoped statuses ("Backlog", "In Progress", "Done") on register
- `organization-creation`: Seed 3 default org-scoped statuses on org create

## Impact

- **DB schema**: `statuses` and `tags` tables altered (nullable FK + new `user_id` FK + CHECK constraint); requires migration `000007`
- **sqlc**: `statuses.sql.go`, `tags.sql.go` regenerated; `tasks.sql.go` gets new `ListMyTasks` query
- **Endpoints**: ~30 new HTTP handlers registered in `internal/endpoints/base.go`
- **Schemas**: New `internal/resources/schemas/task.go`, `sprint.go`, additions to `organization.go`
- **Auth endpoints**: `register.go` and `organizations/create.go` updated to seed default statuses
- **Permissions**: Task permission checks run inside handlers (not middleware) since project context is conditional
