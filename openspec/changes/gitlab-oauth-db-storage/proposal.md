## Why

GitLab OAuth tokens obtained via Keycloak are currently stored only in an HttpOnly cookie, which is ephemeral and lost on session end. The `oauth_accounts` table already exists in the schema and is designed for exactly this purpose but is completely unused. Storing the token server-side means it survives cookie expiry, enables clean server-side lookups by the authenticated user, and removes the need to pass the token through the cookie on every request.

## What Changes

- **`oauth_accounts` schema cleaned up**: drop unused `provider_user_id` (NOT NULL, never populated); make `refresh_token` nullable (Keycloak broker endpoint does not return one for GitLab); add partial unique index on `(user_id, provider) WHERE deleted_at IS NULL` to enforce one active connection per provider per user.
- **New SQL query** `GetOAuthAccountByUserAndProvider` — looks up by `user_id + provider` only (no `provider_user_id`).
- **`POST /api/v1/gitlab/connect`** — after fetching the GitLab token from Keycloak, upserts it into `oauth_accounts` (update if row exists, insert otherwise). No longer sets the `gitlab_token` cookie.
- **`GET /api/v1/gitlab/projects`** — reads token from `oauth_accounts` via authenticated user ID instead of cookie.
- **OAuth repo creation** (`createWithOAuth` in `create.go`) — reads token from `oauth_accounts` instead of cookie.
- **BREAKING**: `gitlab_token` cookie is no longer set or read. Clients that relied on the cookie directly must migrate.
- Cookie helpers `SetGitLabTokenCookie` / `ClearGitLabTokenCookie` and the `GitLabTokenCookie` constant are removed.

## Capabilities

### New Capabilities

- `gitlab-oauth-account`: Persist and retrieve a user's GitLab OAuth access token in `oauth_accounts`, scoped to the authenticated app user. Supports upsert on reconnect and lookup by `user_id + provider`.

### Modified Capabilities

<!-- none — existing gitlab connect/projects/repo-create behavior is unchanged from the outside; only the storage mechanism changes -->

## Impact

- `.sql/schema.sql` + new migration — drop `provider_user_id`, nullable `refresh_token`, add partial unique index.
- `.sql/queries/oauth_accounts.sql` — add `GetOAuthAccountByUserAndProvider`; update `CreateOAuthAccount` to remove `provider_user_id` and `refresh_token` params.
- `internal/db/` — re-generated via `make sqlc`.
- `internal/endpoints/gitlab/connect.go` — upsert token into DB; remove `SetGitLabTokenCookie`.
- `internal/endpoints/gitlab/projects.go` — read token from DB; remove cookie read.
- `internal/endpoints/projects/repositories/create.go` (`createWithOAuth`) — read token from DB; remove cookie read.
- `internal/resources/utils/cookies.go` — remove GitLab cookie helpers.
