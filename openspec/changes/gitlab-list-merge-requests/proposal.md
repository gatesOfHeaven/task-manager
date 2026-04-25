## Why

The app already integrates with GitLab for repository management and code review, but there is no way for users to browse merge requests for a connected repository from within the app. Adding a list endpoint closes the gap between repository connection and day-to-day MR visibility.

## What Changes

- New endpoint `GET /api/v1/organizations/{orgId}/projects/{projectId}/repositories/{repoId}/merge_requests` that proxies GitLab's MR list API
- Support for filtering by `state`, `iids` (comma-separated), `milestone`, `labels`, and `myReactionEmoji` query params
- New `FetchMergeRequests` method on `GitLabService` supporting both PAT and OAuth auth modes
- New response schema `MergeRequestResponse` and query schema `ListMergeRequestsQuery`

## Capabilities

### New Capabilities

- `gitlab-list-merge-requests`: List merge requests for a connected repository, with filtering by state, IIDs, milestone, labels, and reaction emoji. Supports both PAT and OAuth auth modes via the existing repository auth model.

### Modified Capabilities

(none)

## Impact

- `internal/integrations/gitlab/schemas.go` — new `mergeRequestListItemSchema`, `MRListParams`
- `internal/integrations/gitlab/service.go` — new `FetchMergeRequests` method
- `internal/resources/schemas/gitlab.go` — new `MergeRequestResponse`, `ListMergeRequestsQuery`
- `internal/endpoints/projects/repositories/merge_requests.go` — new endpoint file
- `internal/endpoints/base.go` — register new endpoint under `RepositoryPermissionMiddleware(repository:read)`
