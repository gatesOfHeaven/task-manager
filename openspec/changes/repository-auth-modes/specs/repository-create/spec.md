## ADDED Requirements

### Requirement: Repository creation supports two auth modes
The endpoint `POST /api/v1/organizations/{orgId}/projects/{projectId}/repositories` SHALL accept an `authType` field in the request body with value `"oauth"` or `"pat"`, and route to the appropriate authentication and fetching logic for each mode.

#### Scenario: authType is missing
- **WHEN** a request is made without an `authType` field
- **THEN** the system SHALL return `400 Bad Request`

#### Scenario: authType is an unrecognized value
- **WHEN** a request is made with `authType` set to any value other than `"oauth"` or `"pat"`
- **THEN** the system SHALL return `400 Bad Request`

---

### Requirement: PAT mode requires token fields
In `authType: "pat"` mode, the system SHALL require `gitHostUrl`, `secretKey`, and `expirationDate` in the request body. Behavior is otherwise identical to the previous implementation.

#### Scenario: PAT mode with all required fields
- **WHEN** `authType` is `"pat"` and `gitHostUrl`, `secretKey`, and `expirationDate` are all present and valid
- **THEN** the system SHALL fetch repository info using the private token, store the repository, bind webhooks, and return `201 Created`

#### Scenario: PAT mode missing secretKey
- **WHEN** `authType` is `"pat"` and `secretKey` is absent or empty
- **THEN** the system SHALL return `400 Bad Request`

#### Scenario: PAT mode missing expirationDate
- **WHEN** `authType` is `"pat"` and `expirationDate` is absent or empty
- **THEN** the system SHALL return `400 Bad Request`

#### Scenario: PAT mode missing gitHostUrl
- **WHEN** `authType` is `"pat"` and `gitHostUrl` is absent or empty
- **THEN** the system SHALL return `400 Bad Request`

---

### Requirement: OAuth mode reads token from cookie and uses gitlabProjectId
In `authType: "oauth"` mode, the system SHALL read the GitLab OAuth token from the `gitlab_token` HttpOnly cookie and use `gitlabProjectId` (int32) from the request body to identify the target repository. `gitHostUrl` defaults to `https://gitlab.com`.

#### Scenario: OAuth mode with valid cookie and project ID
- **WHEN** `authType` is `"oauth"`, `gitlabProjectId` is a valid GitLab project ID, and a valid `gitlab_token` cookie is present
- **THEN** the system SHALL fetch repository info by ID using the OAuth token, store the repository with null `secret_key` and null `secret_expires_at`, and return `201 Created`

#### Scenario: OAuth mode with missing gitlab_token cookie
- **WHEN** `authType` is `"oauth"` and the `gitlab_token` cookie is absent or empty
- **THEN** the system SHALL return `401 Unauthorized` with code `"gitlab-not-connected"`

#### Scenario: OAuth mode with missing gitlabProjectId
- **WHEN** `authType` is `"oauth"` and `gitlabProjectId` is absent or zero
- **THEN** the system SHALL return `400 Bad Request`

#### Scenario: OAuth mode with invalid or expired token
- **WHEN** `authType` is `"oauth"` and the `gitlab_token` cookie contains an invalid or expired token
- **THEN** the system SHALL return `401 Unauthorized` with code `"gitlab-token-invalid"`

#### Scenario: OAuth mode project not found
- **WHEN** `authType` is `"oauth"` and the GitLab API returns no project for the given ID
- **THEN** the system SHALL return `404 Not Found`

---

### Requirement: Duplicate repositories are rejected for both auth modes
Regardless of `authType`, the system SHALL reject creation if a repository with the same `githost_type` and either the same `internal_id` or `name` already exists for the project.

#### Scenario: Duplicate detected in OAuth mode
- **WHEN** `authType` is `"oauth"` and a repository with the same GitLab project ID is already linked to the project
- **THEN** the system SHALL return `409 Conflict`

#### Scenario: Duplicate detected in PAT mode
- **WHEN** `authType` is `"pat"` and a repository with the same GitLab project ID or name is already linked to the project
- **THEN** the system SHALL return `409 Conflict`

---

### Requirement: Webhooks are bound only in PAT mode
The system SHALL bind push and MR webhooks to the repository only when `authType` is `"pat"`. OAuth-connected repositories SHALL be stored without webhook binding.

#### Scenario: Webhooks created for PAT repo
- **WHEN** a repository is successfully created with `authType: "pat"`
- **THEN** the system SHALL register push and MR event webhooks on the GitLab project

#### Scenario: No webhooks for OAuth repo
- **WHEN** a repository is successfully created with `authType: "oauth"`
- **THEN** the system SHALL NOT register any webhooks on the GitLab project

---

### Requirement: repositories.secret_key and secret_expires_at are nullable
The `repositories` table SHALL allow `secret_key` and `secret_expires_at` to be NULL, representing OAuth-connected repositories that have no static private token.

#### Scenario: OAuth repo stored with null secret fields
- **WHEN** a repository is created with `authType: "oauth"`
- **THEN** the stored `secret_key` SHALL be NULL and `secret_expires_at` SHALL be NULL in the database

#### Scenario: PAT repo stored with non-null secret fields
- **WHEN** a repository is created with `authType: "pat"`
- **THEN** the stored `secret_key` SHALL be the provided token and `secret_expires_at` SHALL be the parsed expiration date
