# Project Repositories Endpoints

## Overview

This module implements repository management inside a project scope:

- Create repository
- List repositories (with optional active/expired filter)
- Get repository by ID
- Update repository
- Soft-delete repository

The module is designed to stay thin and rely on:

- SQL queries in [.sql/queries/repositories.sql](../../../../.sql/queries/repositories.sql)
- Context and authorization middlewares in [internal/middlewares/project.go](../../../middlewares/project.go) and [internal/middlewares/repository.go](../../../middlewares/repository.go)
- Shared request/response contracts in [internal/resources/schemas/project.go](../../../resources/schemas/project.go)

## Route Surface

Registered in [internal/endpoints/base.go](../../../base.go):

- `POST /api/v1/organizations/{orgId}/projects/{projectId}/repositories`
	- Endpoint: [create.go](create.go)
	- Middleware: `ProjectPermissionMiddleware(project:manage_repositories)`

- `GET /api/v1/organizations/{orgId}/projects/{projectId}/repositories`
	- Endpoint: [list.go](list.go)
	- Middleware: `ProjectPermissionMiddleware(project:read_repositories)`

- `GET /api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}`
	- Endpoint: [get.go](get.go)
	- Middleware: `RepositoryPermissionMiddleware(repository:read)`

- `PATCH /api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}`
	- Endpoint: [update.go](update.go)
	- Middleware: `RepositoryPermissionMiddleware(repository:update)`

- `DELETE /api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}`
	- Endpoint: [delete.go](delete.go)
	- Middleware: `RepositoryPermissionMiddleware(repository:delete)`

## Authorization Model

There are two permission layers:

1. Project-level permissions (for collection-level operations)

- `project:manage_repositories` for create
- `project:read_repositories` for list

These are checked via `ProjectPermissionMiddleware` using `ProjectContext`.

2. Repository-level action permissions (for single-repository operations)

- `repository:read`
- `repository:update`
- `repository:delete`

These are checked via `RepositoryPermissionMiddleware`.

Important:

- Repository permissions are resolved from the actor project role (`project_roles.repository_permissions`), not from the repository row itself.
- `RepositoryContext` query is used in middleware to load repository + project + member + role + org + user context, then role permissions are validated.

See [internal/middlewares/repository.go](../../../middlewares/repository.go).

## Request Contracts

Defined in [internal/resources/schemas/project.go](../../../resources/schemas/project.go).

### CreateRepositoryBody

- `gitHostType` (required, one of: `gitlab`, `github`)
- `gitHostUrl` (required URL)
- `internalId` (required)
- `secretKey` (required)
- `expirationDate` (required)

### UpdateRepositoryBody

All fields optional:

- `gitHostType`
- `gitHostUrl`
- `internalId`
- `secretKey`
- `expirationDate`

### ListRepositoriesQuery

- `actives` (optional, `true` or `false`)

Behavior:

- missing `actives`: returns all non-deleted repositories in project
- `actives=true`: returns repositories with `secret_expires_at > now()`
- `actives=false`: returns repositories with `secret_expires_at <= now()`

## Response Contract

The repository response currently includes:

- `id`
- `project`
- `gitHostType`
- `gitHostUrl`
- `internalId`
- `secretExpiresAt`
- `createdAt`
- `updatedAt`

Mapped in [base.go](base.go) via `toRepositoryResponse`.

## Date/Time Handling

On create and update, input `expirationDate` is parsed as UTC and converted to server local timezone before DB write:

- helper: `dblib.ParseUTCTimestampToLocal`
- file: [pkg/dblib/conv.go](../../../../pkg/dblib/conv.go)

Supported input formats:

- RFC3339 / RFC3339Nano datetime
- Date-only `YYYY-MM-DD` (interpreted as midnight UTC)

Invalid parse returns `422 Unprocessable Entity`.

## Unique Constraints

The repository table enforces two compound unique constraints per project:

1. `unique (project, githost_type, internal_id)` — one GitLab/GitHub project per project
2. `unique (project, githost_type, name)` — no duplicate repository names per host type

Both constraints are validated in the Create and Update endpoints before database operations, returning `409 Conflict` if a violation is detected.

Queries are in [`.sql/queries/repositories.sql`](../../../../.sql/queries/repositories.sql):

- `CreateRepository`
- `GetRepositoryByID`
- `ListRepositoriesByProject`
- `ListActiveRepositoriesByProject`
- `ListExpiredRepositoriesByProject`
- `UpdateRepository`
- `DeleteRepository`
- `RepositoryContext`

Notes:

- All read/list queries filter `deleted_at is null`.
- Delete is a soft delete (`update ... set deleted_at = now()`).
- List uses DB time (`now()`) for active/expired partition.

## Endpoint Behavior Summary

### Create

File: [create.go](create.go)

- Resolves project from middleware context
- Normalizes `gitHostUrl` and `internalId` (trim spaces and `/`)
- Normalizes `secretKey` (trim spaces)
- Parses `expirationDate` with UTC -> local conversion
- **Validates unique constraints before inserting:**
  - Checks if any existing repository in the project has the same `githost_type` AND either the same `internal_id` OR `name`
  - Returns `409 Conflict` if a duplicate is found
- Inserts repository and returns `201 Created`

### List

File: [list.go](list.go)

- Resolves project from middleware context
- Selects SQL query based on `actives` filter
- Returns empty list on no rows
- Returns `200 OK`

### Get

File: [get.go](get.go)

- Uses repository from middleware context
- Returns `200 OK`

### Update

File: [update.go](update.go)

- Uses existing repository from middleware context
- **Validates unique constraints before updating:**
  - Checks if any other existing repository in the project has the same `githost_type` AND either the same `internal_id` OR `name`
  - Returns `409 Conflict` if a conflicting repository is found
- Applies patch semantics (only provided fields overwrite)
- Parses `expirationDate` when provided
- Returns `200 OK`

### Delete

File: [delete.go](delete.go)

- Uses repository from middleware context
- Soft-deletes repository
- Returns `204 No Content`

## Related Files

- Mapper and response shaping: [base.go](base.go)
- Project permission middleware: [internal/middlewares/project.go](../../../middlewares/project.go)
- Repository permission middleware: [internal/middlewares/repository.go](../../../middlewares/repository.go)
- Route registration: [internal/endpoints/base.go](../../../base.go)
- Repository schema/query contracts: [internal/resources/schemas/project.go](../../../resources/schemas/project.go), [.sql/queries/repositories.sql](../../../../.sql/queries/repositories.sql)
- GitLab integration service: [internal/integrations/gitlab/service.go](../../../integrations/gitlab/service.go)

## GitLab API Usage

The Create endpoint integrates with GitLab to bind repositories and set up webhooks. The following GitLab APIs are called:

### `GET /api/v4/projects?membership=true`

- Called by: `FetchRepoInfo()` in GitLab service
- Purpose: Retrieve the authenticated user's GitLab projects
- Used in: Create endpoint to fetch repository metadata (project ID, name, namespace)

### `POST /api/v4/projects/{projectId}/hooks`

- Called by: `BindWebhooks()` in GitLab service
- Purpose: Create project-level webhooks for event notifications
- Called twice per repository:
  1. Push webhook: `POST /api/v1/webhooks/push`
  2. Merge request webhook: `POST /api/v1/webhooks/mr`
- Authentication: Via `X-GitLab-Secret` header (private token)
- Used in: Create endpoint (after repository is persisted to DB)

All GitLab API calls include:
- `Private-Token` header with the user's GitLab personal access token
- Request/response logging via `gitlab.gitLabClient` wrapper
- Error handling that propagates failures as `500 Internal Server Error`
