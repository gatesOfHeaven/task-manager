## ADDED Requirements

### Requirement: Presign request must include file size and it must not exceed 15 MB
The system SHALL accept a `fileSize` (bytes) field in the presign request body. The system MUST reject any request where `fileSize` is less than 1 or exceeds 15,728,640 bytes (15 MB). When accepted, the declared `file_size` SHALL be stored on the `task_attachments` row.

#### Scenario: Valid file size accepted
- **WHEN** a caller sends a presign request with `fileSize` between 1 and 15,728,640 inclusive
- **THEN** the server returns 201 with `{fileId, uploadUrl}` and the `file_size` column is set to the declared value

#### Scenario: File size exceeds 15 MB returns 400
- **WHEN** a caller sends a presign request with `fileSize` greater than 15,728,640
- **THEN** the server returns 400 Bad Request with an error indicating the file is too large

#### Scenario: File size zero or negative returns 422
- **WHEN** `fileSize` is 0 or negative
- **THEN** the server returns 422 Unprocessable Entity

#### Scenario: Missing file size returns 422
- **WHEN** the presign request body omits `fileSize`
- **THEN** the server returns 422 Unprocessable Entity

### Requirement: Confirm endpoint re-validates actual uploaded file size
The system SHALL check the actual object size in MinIO via `StatObject` during the confirm call. If the actual size exceeds 15,728,640 bytes, the system MUST reject the confirm, delete the MinIO object, and delete the `pending` attachment row.

#### Scenario: Actual size within limit confirms successfully
- **WHEN** the actual MinIO object size is ≤ 15,728,640 bytes
- **THEN** the attachment is confirmed and the server returns 200

#### Scenario: Actual size exceeds limit is rejected
- **WHEN** the actual MinIO object size is greater than 15,728,640 bytes
- **THEN** the server deletes the MinIO object, deletes the attachment row, and returns 400 Bad Request

### Requirement: file_size is included in attachment responses
The system SHALL include `fileSize` (in bytes) in `AttachmentResponse` objects returned by the confirm endpoint and the list endpoint.

#### Scenario: Confirm response includes fileSize
- **WHEN** a confirm call succeeds
- **THEN** the response body includes `fileSize` matching the value stored in `task_attachments.file_size`

#### Scenario: List response includes fileSize per attachment
- **WHEN** a caller lists confirmed attachments for a task
- **THEN** each attachment object in the array includes a `fileSize` field
