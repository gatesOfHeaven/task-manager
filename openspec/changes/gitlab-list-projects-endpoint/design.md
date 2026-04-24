## Context

The repository connection flow needs a "pick a GitLab project" dropdown. Users authenticate via Keycloak (which brokers GitLab OAuth2), and the frontend stores the resulting GitLab access token in an HTTP-only, SameSite-strict cookie named `gitlab_token`. The backend must expose an endpoint that reads this cookie and proxies the GitLab project list back to the client.

The existing `gitLabClient` in `internal/integrations/gitlab/client.go` uses `Private-Token` header (personal access tokens). GitLab OAuth2 tokens require `Authorization: Bearer` instead. Both flows must coexist.

## Goals / Non-Goals

**Goals:**
- `GET /api/v1/gitlab/projects` returns the authenticated user's GitLab project list
- Two distinct 401 codes so the frontend shows the right recovery UI
- Zero impact on existing personal-access-token flows

**Non-Goals:**
- GitLab OAuth2 callback / token issuance (frontend + Keycloak handle this)
- Pagination (first page with `per_page=100` is sufficient for the dropdown)
- Support for self-hosted GitLab instances (only `gitlab.com` for now)
- Token refresh (token expiry surfaces as `gitlab-token-invalid`; re-auth via Keycloak)

## Decisions

### 1. Cookie name: `gitlab_token`

The existing `access_token` cookie is the Keycloak JWT read by `authMiddleware`. Reusing the same name would cause the middleware to validate a GitLab OAuth token as a Keycloak JWT, breaking authentication. A distinct name avoids all collision.

### 2. Read cookie directly in the handler, not via struct tag binding

The framework's `bindCookies()` returns a 422 validation error for missing required fields. The spec requires 401 for a missing GitLab cookie. Reading directly from `req.Ctx.Request.Header.Cookie("gitlab_token")` and returning `ErrUnauthorized` keeps the correct semantics.

### 3. `OAuthToken` field on `GitLabService`, auth header selected in `gitLabClient.Do()`

Adding a second field (`OAuthToken string`) to `GitLabService` and switching the auth header in the client is the minimal change that supports both auth modes without duplication. Alternative — a separate `GitLabOAuthService` type — would duplicate all method implementations for no benefit at this scale.

### 4. New `FetchMemberProjects()` method, `per_page=100`

Calls `GET /api/v4/projects?membership=true&per_page=100`. The earlier `FetchRepoInfo()` was replaced by `FetchRepoInfoByPath()`; the membership listing now has a proper home with a clear purpose.

### 5. Forward GitLab error codes verbatim

- GitLab 401 → app 401 with code `gitlab-token-invalid`
- GitLab other errors → app 502 with the GitLab message forwarded

The frontend uses `gitlab-token-invalid` to show the "choose auth method" picker (personal access token vs OAuth2).

## Risks / Trade-offs

- **Token size in cookie** — GitLab OAuth tokens are short (~40 chars), well within cookie limits. Not a concern.
- **Token expiry is opaque to the server** — The server has no way to proactively refresh; expiry surfaces as a `gitlab-token-invalid` 401. The frontend must handle re-auth. This is acceptable for now.
- **100-project cap** — Users with >100 GitLab projects won't see them all. Acceptable for the initial dropdown; pagination can be added later if needed.
- **gitlab.com hardcoded** — Self-hosted GitLab support requires an env var or per-request base URL. Not in scope now; the code is structured to make this a one-line change later.
