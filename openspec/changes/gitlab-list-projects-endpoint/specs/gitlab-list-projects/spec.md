## ADDED Requirements

### Requirement: List GitLab member projects via OAuth2 token
The system SHALL expose `GET /api/v1/gitlab/projects` that reads the user's GitLab OAuth2 access token from the `gitlab_token` HTTP-only cookie, calls `GET /api/v4/projects?membership=true&per_page=100` on `https://gitlab.com`, and returns the project list as JSON. The endpoint SHALL require an active Keycloak session (enforced by `AuthInDBMiddleware`).

#### Scenario: Successful project listing
- **WHEN** an authenticated user calls `GET /api/v1/gitlab/projects` with a valid `gitlab_token` cookie
- **THEN** the system returns HTTP 200 with a JSON array of objects each containing `id`, `name`, `pathWithNamespace`, `webUrl`, and `httpUrlToRepo`

#### Scenario: Missing gitlab_token cookie
- **WHEN** an authenticated user calls `GET /api/v1/gitlab/projects` without a `gitlab_token` cookie
- **THEN** the system returns HTTP 401 with error code `gitlab-not-connected`

#### Scenario: Invalid or expired GitLab token
- **WHEN** an authenticated user calls `GET /api/v1/gitlab/projects` with a `gitlab_token` cookie that GitLab rejects (401)
- **THEN** the system returns HTTP 401 with error code `gitlab-token-invalid`

#### Scenario: No Keycloak session
- **WHEN** an unauthenticated request (no `access_token` cookie) is made to `GET /api/v1/gitlab/projects`
- **THEN** the system returns HTTP 401 before the GitLab cookie is ever checked

#### Scenario: GitLab API unavailable or other error
- **WHEN** GitLab returns a non-401 error (e.g., 500, 503)
- **THEN** the system returns HTTP 502 with the GitLab error message forwarded to the client

### Requirement: OAuth2 Bearer auth support in GitLab client
The `GitLabService` SHALL support OAuth2 access tokens in addition to personal access tokens. When `OAuthToken` is set, the client SHALL send `Authorization: Bearer <token>`; otherwise it SHALL send `Private-Token: <token>`. Existing callers that only set `PrivateToken` SHALL be unaffected.

#### Scenario: OAuth2 token takes precedence
- **WHEN** `GitLabService` is constructed with a non-empty `OAuthToken`
- **THEN** all outgoing GitLab API calls use `Authorization: Bearer <OAuthToken>`

#### Scenario: Personal access token unchanged
- **WHEN** `GitLabService` is constructed with only `PrivateToken` set (existing behaviour)
- **THEN** all outgoing GitLab API calls use `Private-Token: <PrivateToken>` as before

### Requirement: gitlab_token cookie constant
The system SHALL define `GitLabTokenCookie = "gitlab_token"` in `internal/resources/utils/cookies.go` so the cookie name is never hardcoded in multiple places.

#### Scenario: Constant used in endpoint
- **WHEN** the listing endpoint reads the GitLab token from the request
- **THEN** it references the `GitLabTokenCookie` constant, not a raw string literal
