## Context

The app has a `GitLabService` in `internal/integrations/gitlab/service.go` that already supports fetching a single MR (`FetchMergeRequestMetadata`) and listing projects. Repository endpoints in `internal/endpoints/projects/repositories/` use `RepositoryPermissionMiddleware` which loads the full `db.Repository` (including `internal_id` and auth mode) into context. The auth mode is determined by whether `secret_key` is NULL (OAuth) or not (PAT).

## Goals / Non-Goals

**Goals:**
- Expose GitLab's MR list API through our permission model
- Support both PAT and OAuth auth modes, consistent with `sync.go`
- Support filtering by `state`, `iids`, `milestone`, `labels`, `myReactionEmoji`
- Return a curated, camelCase response shape

**Non-Goals:**
- Pagination (not implemented; GitLab returns up to 20 by default)
- Caching MR data in our database
- GitHub support (GitLab only, same constraint as sync)

## Decisions

### 1. Endpoint placed under `/repositories/{repoId}/merge_requests`, not `/gitlab/projects/{id}/merge_requests`

The repository-scoped path reuses `RepositoryPermissionMiddleware` for free: it enforces `repository:read`, loads `db.Repository` into context (no extra DB call), and supports both auth modes. A `/gitlab/*` proxy would bypass permissions and be OAuth-only.

### 2. `iids` accepted as comma-separated string, forwarded as `iids[]` repeated params to GitLab

The `bindQuery` parser in `pkg/httplib/request.go` only handles scalar types (`string`, `int`, `bool`). Extending it for `[]string` is out of scope. Comma-splitting in the service method is the minimal-change path. GitLab accepts `iids[]=42&iids[]=43`; we build that string from `"42,43"` using `net/url.Values`.

### 3. Auth mode branching mirrors `sync.go`

`secret_key IS NULL` → OAuth: look up `oauth_accounts` by caller's `user_id`.  
`secret_key IS NOT NULL` → PAT: use `secret_key.String` as `PrivateToken`.  
This is the established pattern; no new mechanism needed.

### 4. New `mergeRequestListItemSchema` internal struct (not reuse `mergeRequestMetadataSchema`)

The list response includes fields not present in the single-MR schema (`assignees`, `labels`, `milestone`, `mergedAt`). Adding them to the existing schema would bloat the single-MR path. A separate internal struct keeps the two concerns independent.

### 5. `GitLabOnly: 501` for non-GitLab repositories

Consistent with `sync.go` — return `501 Not Implemented` if `githost_type != gitlab`.

## Risks / Trade-offs

- **GitLab rate limits** → No mitigation; this is a read-only, user-triggered call. Add rate limiting if abuse is observed.
- **Token expiry for PAT repos** → If PAT is expired, `gitLabClient` returns `InvalidPrivateTokenError` → endpoint returns `403`. Caller must rotate the token. Consistent with sync behavior.
- **OAuth token expiry** → Returns `401 "gitlab-not-connected"` or `403`. Caller must reconnect via `/gitlab/connect`.
- **Large MR lists** → GitLab defaults to 20 per page; no pagination added. Acceptable for now.
