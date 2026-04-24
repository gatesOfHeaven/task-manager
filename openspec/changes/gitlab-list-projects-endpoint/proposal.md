## Why

The repository connection flow requires users to pick a specific GitLab project from a dropdown. Currently there is no endpoint to browse a user's GitLab projects — the only GitLab integration uses personal access tokens scoped to a known project. Adding a listing endpoint backed by the user's GitLab OAuth2 token (obtained via Keycloak as identity broker) fills this gap.

## What Changes

- New `GET /api/v1/gitlab/projects` endpoint that reads the GitLab OAuth2 access token from an HTTP-only cookie (`gitlab_token`), calls `GET /api/v4/projects?membership=true` on GitLab, and returns the project list.
- `GitLabService` gains an `OAuthToken` field; `gitLabClient` selects `Authorization: Bearer` vs `Private-Token` based on which field is set — all existing callers are unaffected.
- New `FetchMemberProjects()` method on `GitLabService` for the listing call.
- New `GitLabTokenCookie = "gitlab_token"` constant in `resources/utils/cookies.go`.
- Two distinct 401 error codes: `gitlab-not-connected` (cookie absent) and `gitlab-token-invalid` (GitLab rejected the token), so the frontend can show the right recovery UI.

## Capabilities

### New Capabilities

- `gitlab-list-projects`: List GitLab projects accessible to the authenticated user via their OAuth2 token, for use in the repository connection dropdown.

### Modified Capabilities

_(none — existing personal-access-token flows are unchanged)_

## Impact

- **New file**: `internal/endpoints/gitlab/projects.go`
- **Modified**: `internal/integrations/gitlab/client.go`, `internal/integrations/gitlab/service.go`, `internal/resources/utils/cookies.go`, `internal/endpoints/base.go`
- **API**: new public route `GET /api/v1/gitlab/projects`, requires active Keycloak session
- **No DB changes, no new env vars, no migrations**

## Out of Scope / Dependencies

`POST /api/v1/gitlab/connect` is the missing piece not covered by this proposal, but it is a prerequisite for the listing endpoint to be useful. This endpoint would receive the GitLab OAuth2 access token from the frontend (after the Keycloak-brokered OAuth dance) and write it into the `gitlab_token` HTTP-only cookie. Without it, the `gitlab_token` cookie is never set and `GET /api/v1/gitlab/projects` will always return `gitlab-not-connected`.
