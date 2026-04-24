## 1. Database Migration

- [x] 1.1 Create `000020_oauth_accounts_cleanup.up.sql`
- [x] 1.2 Create `000020_oauth_accounts_cleanup.down.sql`
- [x] 1.3 Update `schema.sql` to match: remove `provider_user_id`, make `refresh_token` nullable
- [x] 1.4 Apply migration with `make migrate-up` and verify

## 2. SQL Queries + sqlc Regeneration

- [x] 2.1 Update `CreateOAuthAccount` in `.sql/queries/oauth_accounts.sql`
- [x] 2.2 Add `GetOAuthAccountByUserAndProvider` query
- [x] 2.3 Run `make sqlc` to regenerate `internal/db`
- [x] 2.4 Confirm `CreateOAuthAccountParams` no longer has `ProviderUserID` or `RefreshToken` fields

## 3. Update connect.go

- [x] 3.1 In `Handle`, resolve `db.User` from context: `me := httplib.Resolve[db.User](req.Ctx)`
- [x] 3.2 After retrieving `gitlabToken` from Keycloak, call `GetOAuthAccountByUserAndProvider`
- [x] 3.3 If row found → `UpdateOAuthAccountTokens`; if not found → `CreateOAuthAccount`
- [x] 3.4 Remove the `utils.SetGitLabTokenCookie` call
- [x] 3.5 `utils` still used (AccessTokenCookie) — kept

## 4. Update projects.go

- [x] 4.1 Replace cookie read with `GetOAuthAccountByUserAndProvider`
- [x] 4.2 Return `401 "gitlab-not-connected"` if no row found
- [x] 4.3 Use `account.AccessToken` as `OAuthToken` in `GitLabService`
- [x] 4.4 Resolve `db.User` from context at top of `Handle`
- [x] 4.5 Removed `utils` import (no longer needed)

## 5. Update createWithOAuth in create.go

- [x] 5.1 Replace cookie read with `GetOAuthAccountByUserAndProvider`
- [x] 5.2 Resolve `db.User` at start of `createWithOAuth`
- [x] 5.3 Return `401 "gitlab-not-connected"` if no row found
- [x] 5.4 Use `account.AccessToken` as `OAuthToken` in `GitLabService`
- [x] 5.5 Removed fmt.Printf debug log and unused imports (fmt, utils)

## 6. Remove Cookie Helpers

- [x] 6.1 Delete `SetGitLabTokenCookie` and `ClearGitLabTokenCookie` functions from `internal/resources/utils/cookies.go`
- [x] 6.2 Delete the `GitLabTokenCookie` constant
- [x] 6.3 Verified — no remaining references

## 7. Verification

- [x] 7.1 Run `go build ./...` — zero errors
- [x] 7.2 No references to `gitlab_token` cookie or `GitLabTokenCookie` remain
- [ ] 7.3 End-to-end: call `POST /gitlab/connect`, verify row appears in `oauth_accounts`, verify no `gitlab_token` cookie in response
- [ ] 7.4 End-to-end: call `GET /gitlab/projects` — verify it returns projects using the DB-stored token
- [ ] 7.5 End-to-end: call `POST .../repositories` with `authType: "oauth"` — verify repository is created
