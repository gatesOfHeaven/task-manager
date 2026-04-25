## 1. GitLab Integration Layer

- [x] 1.1 Add `mergeRequestListItemSchema` to `internal/integrations/gitlab/schemas.go` with fields: `iid`, `project_id`, `title`, `state`, `draft`, `web_url`, `source_branch`, `target_branch`, `created_at`, `updated_at`, `merged_at`, `author{name, username}`, `assignees[]{name, username}`, `labels[]string`, `milestone*{title}`
- [x] 1.2 Add `MRListParams` struct to `internal/integrations/gitlab/schemas.go` with fields: `State`, `IIDs`, `Milestone`, `Labels`, `MyReactionEmoji` (all strings)
- [x] 1.3 Add `FetchMergeRequests(repoID int32, p MRListParams) ([]mergeRequestListItemSchema, error)` to `internal/integrations/gitlab/service.go` — build URI with `net/url.Values`, split `IIDs` on comma into repeated `iids[]` params, call `gitLabClient[[]mergeRequestListItemSchema]`

## 2. Response Schemas

- [x] 2.1 Add `MRAuthor` struct to `internal/resources/schemas/gitlab.go`: `Name`, `Username` (camelCase JSON tags)
- [x] 2.2 Add `MergeRequestResponse` struct to `internal/resources/schemas/gitlab.go`: `IID`, `ProjectID`, `Title`, `State`, `Draft`, `WebURL`, `SourceBranch`, `TargetBranch`, `Author MRAuthor`, `Assignees []MRAuthor`, `Labels []string`, `Milestone string`, `CreatedAt`, `UpdatedAt`, `MergedAt` (camelCase JSON tags)
- [x] 2.3 Add `ListMergeRequestsQuery` struct to `internal/resources/schemas/gitlab.go`: `State`, `IIDs`, `Milestone`, `Labels`, `MyReactionEmoji` with `query:` tags and `validate:"omitempty,oneof=opened closed merged locked all"` on `State`

## 3. Endpoint

- [x] 3.1 Create `internal/endpoints/projects/repositories/merge_requests.go` with `ListMergeRequestsEndpoint` struct
- [x] 3.2 Implement `GetPath()` returning `/api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests`, `GetMethod()` returning `http.MethodGet`, `GetSummary()`
- [x] 3.3 In `Handle`: resolve `db.Repository` from context; return `501` if `gitHostType != gitlab`
- [x] 3.4 In `Handle`: branch on `existing.SecretKey.Valid` — PAT uses `PrivateToken: existing.SecretKey.String`; OAuth looks up `oauth_accounts` and returns `401 "gitlab-not-connected"` if missing
- [x] 3.5 In `Handle`: call `s.FetchMergeRequests(existing.InternalID, params)` — map `ListMergeRequestsQuery` to `gitlab.MRListParams`
- [x] 3.6 In `Handle`: handle errors — `InvalidPrivateTokenError` → `403`, `ProjectNotFoundError` → `404`, else `500`
- [x] 3.7 In `Handle`: map `[]mergeRequestListItemSchema` to `[]schemas.MergeRequestResponse` and return `200 OK`

## 4. Registration

- [x] 4.1 Register in `internal/endpoints/base.go`: `set(r, projrepos.ListMergeRequestsEndpoint{}, middlewares.RepositoryPermissionMiddleware(db.RepositoryPermissionRepositoryRead))`

## 5. Verification

- [x] 5.1 Run `go build ./...` — zero errors
- [ ] 5.2 Call endpoint with PAT repo — verify MR list returned
- [ ] 5.3 Call endpoint with OAuth repo — verify MR list returned using OAuth token
- [ ] 5.4 Call with `?state=merged` — verify only merged MRs returned
- [ ] 5.5 Call with `?iids=1,2` — verify only those IIDs returned
