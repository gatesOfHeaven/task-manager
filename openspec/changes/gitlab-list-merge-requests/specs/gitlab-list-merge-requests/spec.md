## ADDED Requirements

### Requirement: List merge requests for a connected repository
The system SHALL expose an endpoint `GET /api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests` that returns a filtered list of merge requests from the connected GitLab project. The caller MUST have `repository:read` permission. The endpoint SHALL be GitLab-only and return `501 Not Implemented` for other git host types.

#### Scenario: Successful list with default state
- **WHEN** a caller with `repository:read` sends `GET .../merge_requests` with no query params
- **THEN** the system returns `200 OK` with a list of opened merge requests from GitLab

#### Scenario: Non-GitLab repository
- **WHEN** the repository has `gitHostType != gitlab`
- **THEN** the system returns `501 Not Implemented`

#### Scenario: Missing permission
- **WHEN** the caller does not have `repository:read`
- **THEN** the system returns `403 Forbidden`

### Requirement: Filter merge requests by state
The system SHALL accept a `state` query param forwarded to GitLab. Allowed values: `opened`, `closed`, `merged`, `locked`, `all`. When omitted, GitLab defaults to `opened`.

#### Scenario: Filter by merged state
- **WHEN** the caller sends `?state=merged`
- **THEN** the system returns only merged MRs from GitLab

#### Scenario: Invalid state value
- **WHEN** the caller sends `?state=invalid`
- **THEN** the system returns `422 Unprocessable Entity`

### Requirement: Filter merge requests by IIDs
The system SHALL accept a `iids` query param as a comma-separated list of GitLab MR internal IDs (e.g. `iids=42,43`), split them, and forward each as a separate `iids[]` param to GitLab.

#### Scenario: Filter by specific IIDs
- **WHEN** the caller sends `?iids=42,43`
- **THEN** the system returns only MRs with iid 42 and 43

### Requirement: Filter merge requests by milestone, labels, and reaction emoji
The system SHALL accept `milestone`, `labels`, and `myReactionEmoji` query params and forward them to GitLab's corresponding `milestone`, `labels`, and `my_reaction_emoji` params.

#### Scenario: Filter by label
- **WHEN** the caller sends `?labels=bug,reproduced`
- **THEN** the system returns only MRs with those labels

### Requirement: Auth mode for GitLab calls
The system SHALL determine the auth mode from the repository row. When `secret_key IS NULL` (OAuth), the system SHALL look up the caller's OAuth token from `oauth_accounts`. When `secret_key IS NOT NULL` (PAT), it SHALL use the stored token as a GitLab private token.

#### Scenario: OAuth repo — caller not connected
- **WHEN** the repository uses OAuth and no `oauth_accounts` row exists for the caller
- **THEN** the system returns `401 "gitlab-not-connected"`

#### Scenario: PAT repo — expired token
- **WHEN** the repository uses PAT and the token is invalid or expired
- **THEN** the system returns `403 Forbidden`

### Requirement: Merge request response shape
Each MR in the response SHALL include: `iid`, `projectId`, `title`, `state`, `draft`, `webUrl`, `sourceBranch`, `targetBranch`, `author` (name, username), `assignees` (array of name, username), `labels` (string array), `milestone` (title string or empty), `createdAt`, `updatedAt`, `mergedAt`.

#### Scenario: Response fields present
- **WHEN** GitLab returns a list of MRs
- **THEN** each item in the response contains all required fields with camelCase keys
