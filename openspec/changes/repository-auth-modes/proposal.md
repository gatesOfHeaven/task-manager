## Why

The existing "Create Repository" endpoint only supports Personal Access Tokens (PAT). Users who authenticate via GitLab OAuth through Keycloak must go through a separate, incomplete flow that stores a GitLab OAuth token in a cookie but never actually links a repository to a project. Closing this gap enables seamless repository connection for SSO users without requiring them to create and manage a separate PAT.

## What Changes

- Add `authType` field (`"oauth"` | `"pat"`) to the create-repository request body.
- `"pat"` mode: existing behavior unchanged — requires `gitHostUrl`, `secretKey`, `expirationDate`.
- `"oauth"` mode: reads `gitlab_token` from the HttpOnly cookie set by `POST /api/v1/gitlab/connect`, requires only `gitlabProjectId`; `gitHostUrl` defaults to `https://gitlab.com`; no webhook binding (no stable secret available).
- **BREAKING** (schema only): `secret_key` and `secret_expires_at` columns on `repositories` table changed from `NOT NULL` to nullable to accommodate OAuth-connected repos that have no static token.
- DB migration to alter `repositories` table; sqlc re-generation required.

## Capabilities

### New Capabilities

- `repository-create`: Create/link a project repository via two auth modes — OAuth (cookie-based GitLab token) or PAT (user-supplied private access token). Includes duplicate detection, DB persistence, and conditional webhook binding.

### Modified Capabilities

<!-- none -->

## Impact

- `internal/resources/schemas/project.go` — `CreateRepositoryBody` gains `authType` and `gitlabProjectId` fields; existing fields become conditionally required.
- `internal/endpoints/projects/repositories/create.go` — branching logic for OAuth vs PAT paths.
- `.sql/schema.sql` + new migration — `repositories.secret_key` and `repositories.secret_expires_at` become nullable.
- `internal/db/repositories.sql.go` — re-generated after query update (`secret_key` → `pgtype.Text`).
- `internal/integrations/gitlab/service.go` — `FetchRepoInfoByID` used in OAuth path (already exists).
- `internal/resources/utils/cookies.go` — `GitLabTokenCookie` constant read in new path (already exists).
