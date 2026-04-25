# Sprint Task Pull Requests Endpoints

## Overview

This package implements two endpoints for managing pull requests linked to a sprint task:

- **Create** a merge request on GitLab and record it against the task
- **List** all pull requests linked to a task

Pull requests are created directly in the connected GitLab repository and stored locally so they appear in the task timeline. The title and description are generated automatically by the server — the caller only supplies the repository and source branch.

Relies on:

- SQL queries in [.sql/queries/task_events.sql](../../../../../../.sql/queries/task_events.sql)
- Task permission middleware in [internal/middlewares/task.go](../../../../middlewares/task.go)
- Request/response contracts in [internal/resources/schemas/task.go](../../../../resources/schemas/task.go)
- GitLab integration service in [internal/integrations/gitlab/service.go](../../../../integrations/gitlab/service.go)

---

## Route Surface

Registered in [internal/endpoints/base.go](../../../base.go):

- `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests`
  - Endpoint: [create.go](create.go)
  - Middleware: `ProjectTaskPermissionMiddleware(task:read)`

- `GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests`
  - Endpoint: [list.go](list.go)
  - Middleware: `ProjectTaskPermissionMiddleware(task:read)`

---

## Authorization

Both endpoints use `ProjectTaskPermissionMiddleware(task:read)`. The middleware validates the full `org → project → sprint → task` chain and checks that the caller's project role contains `task:read`.

---

## Endpoints

### POST — Create Pull Request

**File**: [create.go](create.go)

**Path**: `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests`

#### Request body

```json
{
  "repositoryId": "uuid (required) — ID of a repository belonging to this project",
  "branch":       "string (required) — target branch in GitLab (the branch to merge FROM)"
}
```

#### Generated title and description

The endpoint generates both values automatically — they are never supplied by the caller.

**GitLab MR title** (sent to the API, stored in `pull_requests.name` in the webhooks path):
```
[{pr_uuid}] {project.code}-{task.task_number} implementation
```

**Display name** (stored in `pull_requests.name` for PRs created through this endpoint, returned to the frontend):
```
{project.code}-{task.task_number} implementation
```

The `[{pr_uuid}]` prefix is used by the GitLab webhook handler (`handleMRClose`, `handleMRReview`) to correlate incoming webhook events back to the local PR record. It is stripped before returning data to the frontend in both endpoints.

**MR description** (informational, sent to GitLab only):
```
Source branch: `{branch}`
Target branch: `{default_branch}`
Task: {project.code}-{task.task_number}
```

#### Target branch

The target branch is always `repositories.default_branch` — the repository's configured default branch

#### Algorithm

1. Resolve `db.Task`, `db.User`, `db.Project` from middleware context
2. Parse and validate `repositoryId`; fetch the repository scoped to the project via `GetRepositoryByID` — returns `404` if not found
3. Reject non-GitLab repositories with `501 Not Implemented`
4. Read `repositories.default_branch` as the MR target branch — returns `400` if not configured
5. Determine auth mode: `secret_key IS NULL` → OAuth, otherwise PAT
   - OAuth: look up the caller's token from `oauth_accounts`; returns `401 "gitlab-not-connected"` if missing
   - PAT: use stored `secret_key`
6. Open a DB transaction:
   a. Call `CreatePullRequestReturning` — inserts a `task_events` row (`pr:opened`) and a `pull_requests` row (placeholder `external_pr_number = 0`, `state = "opened"`); returns the DB-generated `pr.id`
   b. Build `gitlabTitle = "[{pr.id}] {project.code}-{task.task_number} implementation"` and a metadata description using the real UUID
   c. Call `GitLabService.CreateMergeRequest(sourceBranch, targetBranch, gitlabTitle, description)` — if this fails the transaction rolls back and the PR row is never committed
   d. Call `UpdatePullRequestMeta` — sets `external_pr_number`, `name` (display name without prefix), and `state` from the GitLab response
7. Return `201 Created`

#### Success response

```json
{
  "message": { "code": "success", "text": "Pull request created" },
  "data": null
}
```

#### Error responses

| Status | Code | Condition |
|--------|------|-----------|
| `400`  | — | `repositoryId` is not a valid UUID, or repository has no `default_branch` configured |
| `401`  | `gitlab-not-connected` | OAuth repository and caller has not connected their GitLab account |
| `403`  | — | Caller lacks `task:read` permission, or GitLab token is invalid/expired |
| `404`  | — | `repositoryId` does not exist in this project, or GitLab project not found |
| `501`  | `not-implemented` | Repository `gitHostType` is not `gitlab` |
| `500`  | — | DB write failure or unexpected GitLab error |

---

### GET — List Pull Requests

**File**: [list.go](list.go)

**Path**: `GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests`

No request body or query parameters.

#### Algorithm

1. Resolve `db.Task` from middleware context
2. Call `ListTaskPullRequests(task.ID)` — joins `pull_requests` and `repositories`, ordered by `created_at DESC`
3. Strip any `[uuid] ` prefix from `name` before mapping (handles PRs created via GitLab webhook that store the full title)
4. Return `200 OK` with the slice (empty array when none exist)

#### Response shape

```json
{
  "message": { "code": "success", "text": "Pull requests retrieved" },
  "data": [
    {
      "id":                   "uuid",
      "repository":           "uuid",
      "externalPrNumber":     42,
      "name":                 "PROJECT-7 implementation",
      "state":                "opened | merged | closed",
      "branch":               "string — source branch",
      "createdAt":            "timestamp",
      "githostUrl":           "https://gitlab.com",
      "repositoryInternalId": 123
    }
  ]
}
```

`name` is always returned without the `[uuid]` prefix regardless of how the PR was created (API endpoint or GitLab webhook).

The `githostUrl` and `repositoryInternalId` fields let the frontend construct the GitLab MR URL:

```
{githostUrl}/{namespace}/{project}/-/merge_requests/{externalPrNumber}
```

#### Error responses

| Status | Condition |
|--------|-----------|
| `403`  | Caller lacks `task:read` permission or task chain does not resolve |
| `500`  | DB query failure |

---

## Auth Modes for Create

| Auth mode | How detected | GitLab header sent |
|-----------|-------------|-------------------|
| PAT | `repositories.secret_key IS NOT NULL` | `Private-Token: <secret_key>` |
| OAuth | `repositories.secret_key IS NULL` | `Authorization: Bearer <oauth_accounts.access_token>` |

For OAuth repositories the caller must have previously connected their GitLab account via `POST /api/v1/gitlab/connect`.

---

## Related Files

- Route registration: [internal/endpoints/base.go](../../../base.go)
- Task permission middleware: [internal/middlewares/task.go](../../../../middlewares/task.go)
- SQL queries: [.sql/queries/task_events.sql](../../../../../../.sql/queries/task_events.sql)
- Generated DB code: [internal/db/task_events.sql.go](../../../../db/task_events.sql.go)
- Response schemas: [internal/resources/schemas/task.go](../../../../resources/schemas/task.go)
- GitLab integration service: [internal/integrations/gitlab/service.go](../../../../integrations/gitlab/service.go)
- Repository queries: [.sql/queries/repositories.sql](../../../../../../.sql/queries/repositories.sql)
- GitLab MR webhook handler: [internal/endpoints/gitlab/mr.go](../../../../endpoints/gitlab/mr.go)
