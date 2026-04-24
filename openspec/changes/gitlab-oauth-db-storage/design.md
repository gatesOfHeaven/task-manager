## Context

The `oauth_accounts` table was created in the initial schema migration but has never been populated by any endpoint. The GitLab OAuth connect flow (`POST /api/v1/gitlab/connect`) currently exchanges a Keycloak session for a GitLab access token and stores it only in an HttpOnly cookie (`gitlab_token`). All subsequent endpoints that need the token read it from that cookie.

The table has two problems that prevent it from being used as-is:
1. `provider_user_id text NOT NULL` — designed to store the external provider's user ID, but we have no reason to fetch it (we already have our own `user_id`). Populating it would require an extra call to GitLab's `/api/v4/user`.
2. `refresh_token text NOT NULL` — Keycloak's `/broker/gitlab/token` endpoint returns only `access_token` for the GitLab identity provider; no refresh token is issued.

Both columns need to be cleaned up before the table is usable.

All three endpoints that need the token (`connect`, `projects`, `createWithOAuth`) already run under `AuthInDBMiddleware` (directly or via `ProjectPermissionMiddleware`), so `db.User` is already resolved in context — no extra auth steps needed.

## Goals / Non-Goals

**Goals:**
- Store the GitLab OAuth access token in `oauth_accounts` keyed by our app's `user_id` + `provider`.
- Upsert semantics on reconnect: update the token if a row already exists, insert otherwise.
- All three token-consuming endpoints read from DB, not cookie.
- Remove the `gitlab_token` cookie entirely.

**Non-Goals:**
- Refresh token management (not issued by our Keycloak/GitLab setup).
- GitLab user identity linking (we use our own `user_id`, not GitLab's user ID).
- Token expiry tracking (not in scope; the token is opaque and has no expiry we can parse).
- GitHub or other provider support (same table, future work).

## Decisions

### 1. Drop `provider_user_id` entirely

**Decision:** Remove the column via migration.

**Rationale:** It was never populated, serves no query, and populating it would require an unnecessary extra API call. Our `user_id` + `provider` uniquely identifies the account.

**Alternative considered:** Make it nullable — rejected because keeping a dead column with no use adds confusion.

---

### 2. Make `refresh_token` nullable

**Decision:** `ALTER COLUMN refresh_token DROP NOT NULL`.

**Rationale:** The Keycloak broker endpoint does not return a refresh token for the GitLab identity provider. Storing empty string would be dishonest. NULL correctly means "not available."

---

### 3. Partial unique index on `(user_id, provider) WHERE deleted_at IS NULL`

**Decision:** Add a partial unique index instead of a full unique constraint.

**Rationale:** The table uses soft deletes. A full unique constraint would prevent re-connecting after a soft-delete (the old row is still there). A partial index scoped to `deleted_at IS NULL` enforces uniqueness among active records only, allowing reconnect after disconnect.

This index also makes the new `GetOAuthAccountByUserAndProvider` query efficient.

---

### 4. Upsert via SELECT + branch (not `ON CONFLICT`)

**Decision:** In `connect.go`: call `GetOAuthAccountByUserAndProvider`; if found, call `UpdateOAuthAccountTokens`; if not, call `CreateOAuthAccount`.

**Rationale:** `ON CONFLICT` with a partial index requires `ON CONFLICT ON CONSTRAINT <name>` and the constraint must be a named constraint, not an unnamed index — awkward with sqlc. The two-step approach is explicit, readable, and works cleanly with the existing generated queries.

---

### 5. Remove cookie entirely

**Decision:** Stop setting `gitlab_token` cookie in `connect.go`. Remove `SetGitLabTokenCookie`, `ClearGitLabTokenCookie`, and `GitLabTokenCookie` constant.

**Rationale:** With DB storage, the cookie adds no value and is a parallel source of truth that can drift. Clients must call `POST /gitlab/connect` to establish the token; subsequent calls authenticate via the normal session cookie (`access_token`), and the GitLab token is looked up by the server from DB.

## Risks / Trade-offs

- **Breaking cookie clients** → Any client or test that reads the `gitlab_token` cookie directly will break. Mitigation: explicit breaking-change note in the proposal.
- **Soft-delete + reconnect race** → If a user disconnects and immediately reconnects before soft-delete commits, `GetOAuthAccountByUserAndProvider` returns null and a new row is inserted — harmless, the old deleted row stays deleted.
- **No token expiry** → The token stored in DB may expire on GitLab's side. When it does, API calls will return 401. The existing error handling (`InvalidPrivateTokenError → 401 "gitlab-token-invalid"`) already surfaces this. A future improvement could store the expiry or detect 401s and clear the DB row.

## Migration Plan

1. Write `000020_oauth_accounts_cleanup.up.sql`:
   - `ALTER TABLE oauth_accounts DROP COLUMN provider_user_id`
   - `ALTER TABLE oauth_accounts ALTER COLUMN refresh_token DROP NOT NULL`
   - `CREATE UNIQUE INDEX oauth_accounts_user_provider_active ON oauth_accounts (user_id, provider) WHERE deleted_at IS NULL`
2. Write matching down migration.
3. Update `.sql/queries/oauth_accounts.sql` — remove `provider_user_id` from `CreateOAuthAccount`; add `GetOAuthAccountByUserAndProvider`.
4. Run `make sqlc`.
5. Update endpoints: `connect.go`, `projects.go`, `createWithOAuth`.
6. Remove GitLab cookie helpers from `utils/cookies.go`.

**Rollback:** down migration re-adds `provider_user_id NOT NULL DEFAULT ''`, restores `refresh_token NOT NULL DEFAULT ''`, drops the partial index. Endpoint changes would also need reverting.
