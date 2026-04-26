# Pull Request Reviews API

Base path: `/api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests/{prId}/reviews`

All endpoints require **read task permission** on the project.

---

## Concepts

### Draft review
A review that has not been published yet. Every user has at most one draft review per pull request. The draft is created automatically on the first `POST /reviews` call — you never create it explicitly. It is identified internally by a non-null `deleted_at` column (a soft-delete field repurposed to mark unpublished state). Once published via `PUT /reviews`, `deleted_at` is cleared and the review becomes visible to all team members.

### Published review
A review with `deleted_at = null`. Returned in the `publisheds` array of `GET /reviews`. Creates a `pr:review` task event that appears in the task timeline.

---

## Endpoints

### POST — Add comment to draft review

Appends a line comment to the current user's draft review. If no draft exists for this PR, one is created automatically.

```
POST /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests/{prId}/reviews
```

**Request body**
```json
{
  "file":    "src/app.ts",
  "line":    31,
  "comment": "This handler leaks the connection on error"
}
```

| Field     | Type   | Rules               |
|-----------|--------|---------------------|
| `file`    | string | required            |
| `line`    | number | required, min 1     |
| `comment` | string | required, 1–2500 chars |

**Response `201 Created`**
```json
{
  "message": { "code": "success", "text": "Comment added to draft review" },
  "data": {
    "id":        "e3b0c442-...",
    "file":      "src/app.ts",
    "line":      31,
    "content":   "This handler leaks the connection on error",
    "createdAt": "2026-04-26T12:00:00Z"
  }
}
```

**Errors**

| Status | code              | Reason                        |
|--------|-------------------|-------------------------------|
| 400    | `bad-request`     | `prId` is not a valid UUID    |
| 403    | `forbidden`       | missing task read permission  |
| 500    | `internal-error`  | unexpected server error        |

---

### PUT — Publish draft review

Publishes the current user's draft review. This atomically creates a `pr:review` task event (visible in the task timeline) and marks the draft as published.

```
PUT /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests/{prId}/reviews
```

**Request body**
```json
{
  "state":   "approved",
  "summary": "LGTM, just one minor nit"
}
```

| Field     | Type   | Rules                                                    |
|-----------|--------|----------------------------------------------------------|
| `state`   | string | required, one of `approved` `changes_requested` `commented` |
| `summary` | string | optional, max 500 chars                                  |

**Response `202 Accepted`**
```json
{
  "message": { "code": "success", "text": "Review published" },
  "data": null
}
```

**Errors**

| Status | code              | Reason                                     |
|--------|-------------------|--------------------------------------------|
| 400    | `bad-request`     | `prId` is not a valid UUID or invalid state |
| 403    | `forbidden`       | missing task read permission               |
| 404    | `not-found`       | no draft review exists for this user + PR  |
| 500    | `internal-error`  | unexpected server error                    |

---

### GET — List reviews

Returns all published reviews for the pull request plus the current user's draft review (if one exists).

```
GET /api/v1/organizations/{orgId}/projects/{projectId}/sprints/{sprintId}/tasks/{taskId}/pull-requests/{prId}/reviews
```

**No request body.**

**Response `200 OK`**
```json
{
  "message": { "code": "success", "text": "Reviews retrieved" },
  "data": {
    "publisheds": [
      {
        "id": "a1b2c3d4-...",
        "author": {
          "id":   "u-uuid",
          "name": "Alice"
        },
        "state":     "changes_requested",
        "createdAt": "2026-04-25T09:00:00Z",
        "comments": [
          {
            "id":        "c-uuid",
            "file":      "src/app.ts",
            "line":      31,
            "content":   "This handler leaks the connection on error",
            "createdAt": "2026-04-25T08:55:00Z"
          }
        ]
      }
    ],
    "draft": {
      "id":        "d-uuid",
      "state":     "commented",
      "createdAt": "2026-04-26T11:00:00Z",
      "comments": [
        {
          "id":        "c2-uuid",
          "file":      "src/utils.ts",
          "line":      10,
          "content":   "Missing null check",
          "createdAt": "2026-04-26T11:01:00Z"
        }
      ]
    }
  }
}
```

`draft` is `null` when the current user has no active draft for this PR.

**Errors**

| Status | code              | Reason                        |
|--------|-------------------|-------------------------------|
| 400    | `bad-request`     | `prId` is not a valid UUID    |
| 403    | `forbidden`       | missing task read permission  |
| 500    | `internal-error`  | unexpected server error        |

---

## Frontend call algorithm

### Displaying reviews on PR open

```
GET /reviews
  → render publisheds[] (each with author, state badge, comment thread)
  → if draft != null: render the user's in-progress draft in a collapsible panel
```

### Adding a comment

```
user clicks "Add comment" on a diff line
  → POST /reviews { file, line, comment }
  → on 201: append returned comment to local draft state (no need to re-fetch)
```

### Publishing

```
user selects state (approved / changes_requested / commented) and clicks "Submit review"
  → PUT /reviews { state }
  → on 202:
      → remove draft panel from UI
      → GET /reviews  (re-fetch to show the newly published review in publisheds[])
```

### State badge mapping

| `state`              | Display label       | Suggested colour |
|----------------------|---------------------|------------------|
| `approved`           | Approved            | green            |
| `changes_requested`  | Changes requested   | red              |
| `commented`          | Commented           | grey / neutral   |
