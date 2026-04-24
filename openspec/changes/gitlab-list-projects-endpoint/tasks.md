## Tasks

- [x] **Task 1**: Add `GitLabTokenCookie` constant — `internal/resources/utils/cookies.go`
- [x] **Task 2**: Add OAuth2 Bearer support to `gitLabClient` — `internal/integrations/gitlab/client.go` + `service.go`
- [x] **Task 3**: Add `FetchMemberProjects()` to `GitLabService` — `internal/integrations/gitlab/service.go`
- [x] **Task 4**: Add `GitLabProjectResponse` schema — `internal/resources/schemas/gitlab.go`
- [x] **Task 5**: Implement `ListGitLabProjectsEndpoint` — `internal/endpoints/gitlab/projects.go`
- [x] **Task 6**: Register `ListGitLabProjectsEndpoint` in `internal/endpoints/base.go`
- [x] **Task 7**: Implement `ConnectGitLabEndpoint` + cookie helpers — `internal/endpoints/gitlab/connect.go` + `cookies.go`
- [x] **Task 8**: Verify build and smoke-test

---

### Task 1 detail
Add `GitLabTokenCookie = "gitlab_token"` constant alongside `AccessTokenCookie` and `RefreshTokenCookie`.

### Task 2 detail
- Add `OAuthToken string` field to `GitLabService` struct
- In `gitLabClient.Do()`: if `OAuthToken != ""` use `Authorization: Bearer`, else `Private-Token`

### Task 3 detail
`FetchMemberProjects() ([]projectSchema, error)` — calls `GET /api/v4/projects?membership=true&per_page=100`

### Task 4 detail
```go
type GitLabProjectResponse struct {
    ID                int32  `json:"id"`
    Name              string `json:"name"`
    PathWithNamespace string `json:"pathWithNamespace"`
    WebURL            string `json:"webUrl"`
    HTTPURLToRepo     string `json:"httpUrlToRepo"`
}
```

### Task 5 detail
- Read cookie → empty: 401 `gitlab-not-connected`
- Build `GitLabService{BaseUrl: "https://gitlab.com", OAuthToken: token}`
- Call `FetchMemberProjects()` → on 401: `gitlab-token-invalid`; other error: forward
- Map and return 200

### Task 6 detail
```go
set(r, gitlab.ListGitLabProjectsEndpoint{}, middlewares.AuthInDBMiddleware)
```

### Task 7 detail
- `POST /api/v1/gitlab/connect` — body `{accessToken}` → set `gitlab_token` cookie, return 200
- Add `SetGitLabTokenCookie` / `ClearGitLabTokenCookie` to `cookies.go`
- Register: `set(r, gitlab.ConnectGitLabEndpoint{}, middlewares.AuthInDBMiddleware)`

### Task 8 detail
- `go build ./...` clean
- `POST /api/v1/gitlab/connect` → 200, cookie set
- GET with no `access_token` → 401
- GET with no `gitlab_token` → 401 `gitlab-not-connected`
- GET with invalid `gitlab_token` → 401 `gitlab-token-invalid`
- GET with valid `gitlab_token` → 200 with project array
