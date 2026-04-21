## MODIFIED Requirements

### Requirement: Caller can request a pre-signed upload URL for a task attachment
The system SHALL generate a pre-signed MinIO PUT URL when a caller provides a filename, content type, and file size for a task attachment. A `pending` attachment record MUST be inserted before returning the URL. The URL SHALL be valid for 15 minutes. The declared `fileSize` MUST be validated against the 15 MB limit before the presigned URL is issued.

#### Scenario: Successful presign for sprint task
- **WHEN** an authenticated project member sends POST `.../sprints/{sprintId}/tasks/{taskId}/attachments/presign` with `{filename, contentType, fileSize}`
- **THEN** the server returns 201 with `{fileId, uploadUrl}` and a `pending` attachment row exists in `task_attachments` with `file_size` set

#### Scenario: Successful presign for personal task
- **WHEN** an authenticated user sends POST `/api/v1/users/me/tasks/{taskId}/attachments/presign` with `{filename, contentType, fileSize}`
- **THEN** the server returns 201 with `{fileId, uploadUrl}` and a `pending` attachment row exists in `task_attachments` with `file_size` set

#### Scenario: Task not found returns 404
- **WHEN** the `taskId` does not exist or does not belong to the caller's scope
- **THEN** the server returns 404 Not Found

#### Scenario: Missing filename, contentType, or fileSize returns 422
- **WHEN** any of `filename`, `contentType`, or `fileSize` is missing from the request body
- **THEN** the server returns 422 Unprocessable Entity

### Requirement: Caller confirms a completed upload
The system SHALL mark a `pending` attachment as `confirmed` when the caller sends a confirm request after successfully uploading to MinIO directly. The server MUST verify the actual object exists and that its size does not exceed 15 MB before confirming.

#### Scenario: Successful confirm for sprint task
- **WHEN** an authenticated project member sends POST `.../tasks/{taskId}/attachments/{fileId}/confirm`
- **THEN** the attachment row status changes to `confirmed` and the server returns 200 with `{id, filename, contentType, fileSize, createdAt}`

#### Scenario: Successful confirm for personal task
- **WHEN** an authenticated user sends POST `/api/v1/users/me/tasks/{taskId}/attachments/{fileId}/confirm`
- **THEN** the attachment row status changes to `confirmed` and the server returns 200 with the attachment object including `fileSize`

#### Scenario: Confirming a non-existent or already-confirmed attachment returns 404
- **WHEN** `fileId` does not exist or is not in `pending` status for this task
- **THEN** the server returns 404 Not Found

### Requirement: Caller can list confirmed attachments for a task
The system SHALL return all `confirmed` attachments for a given task, ordered by creation time ascending. Each attachment in the response SHALL include a presigned MinIO GET URL valid for 1 hour and the `fileSize` in bytes.

#### Scenario: List attachments for sprint task includes download URL and fileSize
- **WHEN** an authenticated project member sends GET `.../sprints/{sprintId}/tasks/{taskId}/attachments`
- **THEN** the server returns 200 with an array of `{id, filename, contentType, fileSize, createdAt, url}` where `url` is a presigned GET URL valid for 1 hour

#### Scenario: List attachments for personal task includes download URL and fileSize
- **WHEN** an authenticated user sends GET `/api/v1/users/me/tasks/{taskId}/attachments`
- **THEN** the server returns 200 with an array of confirmed attachments each containing `url` and `fileSize` fields

#### Scenario: Task with no confirmed attachments returns empty array
- **WHEN** a task has no `confirmed` attachment rows
- **THEN** the server returns 200 with `[]`

#### Scenario: Presign failure returns 500
- **WHEN** generating the presigned URL for any attachment fails
- **THEN** the server returns 500 Internal Server Error

### Requirement: Dangling pending attachments are cleaned up automatically
The system SHALL run a background worker that periodically removes `pending` attachment rows older than 1 hour along with their corresponding MinIO objects.

#### Scenario: Worker removes stale pending attachment
- **WHEN** a `pending` attachment row has `created_at < now() - interval '1 hour'`
- **THEN** the background worker deletes the MinIO object at `minio_key` and removes the DB row

#### Scenario: Worker does not remove confirmed attachments
- **WHEN** a `confirmed` attachment row exists regardless of age
- **THEN** the background worker leaves it untouched
