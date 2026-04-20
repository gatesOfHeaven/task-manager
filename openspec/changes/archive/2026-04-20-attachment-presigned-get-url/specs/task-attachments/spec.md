## MODIFIED Requirements

### Requirement: Caller can list confirmed attachments for a task
The system SHALL return all `confirmed` attachments for a given task, ordered by creation time ascending. Each attachment in the response SHALL include a presigned MinIO GET URL valid for 1 hour that the client can use to download the file directly.

#### Scenario: List attachments for sprint task includes download URL
- **WHEN** an authenticated project member sends GET `.../sprints/{sprintId}/tasks/{taskId}/attachments`
- **THEN** the server returns 200 with an array of `{id, filename, contentType, createdAt, url}` where `url` is a presigned GET URL valid for 1 hour

#### Scenario: List attachments for personal task includes download URL
- **WHEN** an authenticated user sends GET `/api/v1/users/me/tasks/{taskId}/attachments`
- **THEN** the server returns 200 with an array of confirmed attachments each containing a `url` field

#### Scenario: Task with no confirmed attachments returns empty array
- **WHEN** a task has no `confirmed` attachment rows
- **THEN** the server returns 200 with `[]`

#### Scenario: Presign failure returns 500
- **WHEN** generating the presigned URL for any attachment fails
- **THEN** the server returns 500 Internal Server Error
