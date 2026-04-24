# Sprint Task Events Endpoints

## Overview

This package implements two endpoints for the task activity feed:

- **Create** a comment on a sprint task
- **List** all events for a sprint task

Events are an immutable, append-only record of everything that happened to a task:
user comments, field updates (status changes, assignee changes, etc.), git pushes, and pull request activity. They are the source of truth for the task timeline shown to the frontend.

Relies on:

- SQL queries in [.sql/queries/task_events.sql](../../../../../.sql/queries/task_events.sql)
- Task permission middleware in [internal/middlewares/task.go](../../../../middlewares/task.go)
- Request/response contracts in [internal/resources/schemas/task.go](../../../../resources/schemas/task.go)
- DTO scanner in [internal/resources/dtos/task_event.go](../../../../resources/dtos/task_event.go)

---

## Route Surface

Registered in [internal/endpoints/base.go](../../../base.go):

- `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/events`
  - Endpoint: [comment.go](comment.go)
  - Middleware: `ProjectTaskPermissionMiddleware(task:read)`

- `GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/events`
  - Endpoint: [list.go](list.go)
  - Middleware: `ProjectTaskPermissionMiddleware(task:read)`

---

## Authorization Model

Both endpoints use `ProjectTaskPermissionMiddleware(task:read)`.

The middleware:

1. Resolves the authenticated `db.User` from context (set by `AuthInDBMiddleware`)
2. Calls `TaskContext` query with the full path (`orgId`, `projectId`, `sprintId`, `taskId`, `userId`)
3. Validates the caller's project role contains `task:read`
4. On success, injects into context: `db.Task`, `db.Sprint`, `db.Project`, `db.User`, `db.Organization`, `db.ProjectRole`, `db.ProjectMember`
5. Returns `403 Forbidden` on permission failure or if the task/sprint/project/org chain does not resolve

Endpoints only receive already-validated context — no additional permission checks inside handlers.

---

## Endpoints

### POST — Create Comment

**File**: [comment.go](comment.go)

**Path**: `POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/events`

#### Request body

```json
{
  "content": "string (required, max 5000 chars)"
}
```

Defined in `schemas.CreateTaskCommentBody`.

#### Algorithm

1. Resolve `db.Task` and `db.User` from middleware context
2. Call `CreateCommentTaskEvent(task.ID, user.ID, content)` — inserts one row into `task_events` (type `"comment"`) and one row into `task_event_comments` via a CTE, atomically
3. Return `201 Created` with no data body

#### Response

```json
{
  "message": { "code": "success", "text": "Comment created" },
  "data": null
}
```

#### Error responses

| Status | Condition |
|--------|-----------|
| `400`  | Missing or invalid `content` |
| `403`  | Caller lacks `task:read` permission or task chain does not resolve |
| `422`  | Malformed path parameters |
| `500`  | DB write failure |

---

### GET — List Events

**File**: [list.go](list.go)

**Path**: `GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/events`

No request body or query parameters.

#### Algorithm

1. Resolve `db.Task` from middleware context
2. Call `GetTaskEventsByTask(task.ID)` — a single SQL query that joins all event sub-tables (`task_event_comments`, `task_event_git_pushes`, `task_event_prs`, `pr_reviews`, `pr_review_events`) and the relevant `users` rows via LEFT JOINs, building a `jsonb` payload per row; comment field changes are aggregated with a lateral subquery so 1-to-many does not fan out rows
3. For each returned `[]byte`, call `TaskEventDTO.Scan` to unmarshal the JSONB into a typed Go struct
4. Map each `TaskEventDTO` to `schemas.TaskEventResponse` via `toTaskEventResponse`
5. Return `200 OK` with the slice; on scan or DB error return `500`

Events are ordered by `created_at DESC` (newest first).

#### Response shape

```json
{
  "message": { "code": "success", "text": "Events retrieved" },
  "data": [
    {
      "id":        "uuid",
      "type":      "comment | update | git:push | pr:opened | pr:closed | pr:review",
      "createdAt": "timestamp",

      "comment": {
        "id":        "uuid",
        "content":   "string",
        "createdAt": "timestamp",
        "user": { "id": "uuid", "name": "string" },
        "changes": [
          {
            "id":        "uuid",
            "field":     "status | title | description | assignee | tag | sprint | parent | start_date | end_date",
            "oldValue":  "string",
            "newValue":  "string",
            "createdAt": "timestamp"
          }
        ]
      },

      "gitPush": {
        "repository":        "uuid",
        "lastCommit":        "string (SHA)",
        "lastCommitMessage": "string",
        "totalCommitsCount": 3,
        "gitUserName":       "string",
        "gitUserUsername":   "string",
        "gitUserEmail":      "string",
        "gitUserAvatarUrl":  "string"
      },

      "pr": {
        "id":               "uuid",
        "name":             "string",
        "state":            "string",
        "externalPrNumber": 42,
        "author": { "id": "uuid", "name": "string" }
      },

      "prReview": {
        "state":   "approved | changes_requested | commented",
        "summary": "string",
        "author":  { "id": "uuid", "name": "string" }
      }
    }
  ]
}
```

Union fields (`comment`, `gitPush`, `pr`, `prReview`) are mutually exclusive per event type and will be `null` when not applicable to that event's `type`.

#### Event types reference

| `type`       | Non-null union field | Description |
|--------------|----------------------|-------------|
| `comment`    | `comment`            | User-written comment; `comment.changes` is empty |
| `update`     | `comment`            | Automated field-change record; `comment.content` is `""`, `comment.changes` contains one or more changed fields |
| `git:push`   | `gitPush`            | A git push linked to this task via GitLab webhook |
| `pr:opened`  | `pr`                 | A pull request was opened and linked to this task |
| `pr:closed`  | `pr`                 | A pull request was closed |
| `pr:review`  | `prReview`           | A pull request review was submitted (human or AI) |

#### Error responses

| Status | Condition |
|--------|-----------|
| `403`  | Caller lacks `task:read` permission or task chain does not resolve |
| `422`  | Malformed path parameters |
| `500`  | DB query or JSONB scan failure |

---

## DTO Scanning

`GetTaskEventsByTask` returns raw `[]byte` JSONB rows. Each row is deserialized by `dtos.TaskEventDTO.Scan` ([internal/resources/dtos/task_event.go](../../../../resources/dtos/task_event.go)):

- Top-level keys map to nullable sub-structs via `unmarshalPtr` (returns `nil` on SQL `null`)
- `comment_changes` is a pre-aggregated JSONB array — decoded directly into `[]db.TaskEventCommentChange`
- The result is a fully typed Go struct with no manual field mapping in the handler

---

## Related Files

- Route registration: [internal/endpoints/base.go](../../../base.go)
- Task permission middleware: [internal/middlewares/task.go](../../../../middlewares/task.go)
- SQL queries: [.sql/queries/task_events.sql](../../../../../.sql/queries/task_events.sql)
- Generated DB code: [internal/db/task_events.sql.go](../../../../db/task_events.sql.go)
- DTO: [internal/resources/dtos/task_event.go](../../../../resources/dtos/task_event.go)
- Response schemas: [internal/resources/schemas/task.go](../../../../resources/schemas/task.go)
