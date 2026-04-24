## ADDED Requirements

### Requirement: GitLab OAuth token is persisted in oauth_accounts on connect
When the user calls `POST /api/v1/gitlab/connect`, the system SHALL upsert the GitLab access token into the `oauth_accounts` table, keyed by the authenticated app user's UUID and provider `"gitlab"`. If a row already exists for that user and provider, the access token SHALL be updated. If no row exists, a new row SHALL be inserted.

#### Scenario: First connect stores a new row
- **WHEN** the user calls `POST /api/v1/gitlab/connect` and no `oauth_accounts` row exists for their user ID and provider `"gitlab"`
- **THEN** the system SHALL insert a new row with `user_id`, `provider = "gitlab"`, and the retrieved `access_token`

#### Scenario: Reconnect updates the existing row
- **WHEN** the user calls `POST /api/v1/gitlab/connect` and an active `oauth_accounts` row already exists for their user ID and provider `"gitlab"`
- **THEN** the system SHALL update the existing row's `access_token` and NOT insert a duplicate

#### Scenario: No gitlab_token cookie is set
- **WHEN** the user calls `POST /api/v1/gitlab/connect` and the token is successfully persisted
- **THEN** the response SHALL NOT set a `gitlab_token` cookie

#### Scenario: Keycloak does not have a GitLab connection for this user
- **WHEN** the GitLab token cannot be retrieved from Keycloak (empty token returned)
- **THEN** the system SHALL return `401 Unauthorized` with code `"gitlab-not-connected"` and SHALL NOT write to `oauth_accounts`

---

### Requirement: GitLab projects endpoint reads token from oauth_accounts
The system SHALL look up the authenticated user's GitLab access token from `oauth_accounts` (by `user_id + provider = "gitlab"`) instead of reading it from the `gitlab_token` cookie.

#### Scenario: Token found in database
- **WHEN** the user calls `GET /api/v1/gitlab/projects` and an active `oauth_accounts` row exists for their user ID
- **THEN** the system SHALL use that token to call the GitLab API and return the project list

#### Scenario: No oauth_accounts row exists
- **WHEN** the user calls `GET /api/v1/gitlab/projects` and no active `oauth_accounts` row exists for their user ID
- **THEN** the system SHALL return `401 Unauthorized` with code `"gitlab-not-connected"`

#### Scenario: Token is invalid or expired
- **WHEN** the GitLab API rejects the stored token
- **THEN** the system SHALL return `401 Unauthorized` with code `"gitlab-token-invalid"`

---

### Requirement: OAuth repo creation reads token from oauth_accounts
When creating a repository with `authType: "oauth"`, the system SHALL retrieve the GitLab access token from `oauth_accounts` (by `user_id + provider = "gitlab"`) instead of reading it from the `gitlab_token` cookie.

#### Scenario: Token found and repo created
- **WHEN** the user calls `POST .../repositories` with `authType: "oauth"` and a valid `oauth_accounts` row exists
- **THEN** the system SHALL use the stored token to fetch the repository from GitLab and persist it

#### Scenario: No oauth_accounts row exists
- **WHEN** the user calls `POST .../repositories` with `authType: "oauth"` and no active `oauth_accounts` row exists for their user ID
- **THEN** the system SHALL return `401 Unauthorized` with code `"gitlab-not-connected"`

---

### Requirement: oauth_accounts table does not require provider_user_id or refresh_token
The `oauth_accounts` table SHALL allow rows to be created with only `user_id`, `provider`, and `access_token`. The `provider_user_id` column SHALL be removed. The `refresh_token` column SHALL be nullable.

#### Scenario: Row inserted without provider_user_id
- **WHEN** a new GitLab OAuth account row is inserted
- **THEN** the row SHALL be stored successfully with only `user_id`, `provider`, and `access_token`

#### Scenario: Only one active row per user per provider
- **WHEN** a user has an existing active `oauth_accounts` row for provider `"gitlab"` and connects again
- **THEN** the system SHALL NOT create a second active row for the same `user_id + provider`
