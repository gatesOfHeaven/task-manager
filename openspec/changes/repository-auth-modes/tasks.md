## 1. Database Migration

- [x] 1.1 Create `000019_repository_nullable_secret.up.sql` — `ALTER TABLE repositories ALTER COLUMN secret_key DROP NOT NULL, ALTER COLUMN secret_expires_at DROP NOT NULL`
- [x] 1.2 Create `000019_repository_nullable_secret.down.sql` — backfill nulls with defaults then re-apply `NOT NULL`
- [x] 1.3 Apply the migration and verify the schema change

## 2. SQL Query + sqlc Regeneration

- [x] 2.1 Update `.sql/queries/repositories.sql` — change `CreateRepository` insert so `secret_key` and `secret_expires_at` accept null values (use `sqlc.narg` or nullable parameter type as needed)
- [x] 2.2 Run `make sqlc` to regenerate `internal/db` — confirm `CreateRepositoryParams.SecretKey` becomes `pgtype.Text`
- [x] 2.3 Audit all callsites in `internal/` that set or read `SecretKey` / `SecretExpiresAt` on DB params — update each to use `pgtype.Text{String: val, Valid: true}` for PAT path

## 3. Request Schema

- [x] 3.1 Update `CreateRepositoryBody` in `internal/resources/schemas/project.go`:
  - Add `AuthType string` with `validate:"required,oneof=oauth pat"`
  - Add `GitLabProjectID int32` with `validate:"omitempty"`
  - Change `GitHostURL`, `SecretKey`, `ExpirationDate` to `validate:"omitempty"` (runtime-validated per auth mode)

## 4. Endpoint Handler

- [x] 4.1 Add runtime validation in `create.go` for PAT mode: return `400` if `GitHostURL`, `SecretKey`, or `ExpirationDate` is empty
- [x] 4.2 Add runtime validation in `create.go` for OAuth mode: return `400` if `GitLabProjectID` is zero
- [x] 4.3 Add OAuth cookie read in `create.go`: read `utils.GitLabTokenCookie` from request; return `401 "gitlab-not-connected"` if empty
- [x] 4.4 Implement OAuth branch: construct `GitLabService{OAuthToken: token, BaseUrl: "https://gitlab.com"}`, call `FetchRepoInfoByID(req.Body.GitLabProjectID)`, handle `InvalidPrivateTokenError` → `401 "gitlab-token-invalid"` and `ProjectNotFoundError` → `404`
- [x] 4.5 Implement OAuth DB write: call `CreateRepository` with `SecretKey: pgtype.Text{Valid: false}` and `SecretExpiresAt: pgtype.Timestamptz{Valid: false}` — no `BindWebhooks` call
- [x] 4.6 Wrap PAT path DB write + webhook binding in existing transaction; OAuth path uses a plain `CreateRepository` call (no transaction needed — no external side effect to roll back)
- [x] 4.7 Verify duplicate-detection logic (the `slices.ContainsFunc` check) applies before both branches

## 5. Verification

- [x] 5.1 Build the project — confirm zero compilation errors
- [ ] 5.2 Test PAT flow end-to-end: create a repo with a valid private token and confirm it is stored with non-null `secret_key` and webhooks registered
- [ ] 5.3 Test OAuth flow end-to-end: call `POST /gitlab/connect` to set the cookie, then create a repo with `authType: "oauth"` and confirm `secret_key` and `secret_expires_at` are NULL in DB and no webhooks are created
- [ ] 5.4 Test error cases: missing cookie → 401, missing `gitlabProjectId` → 400, duplicate → 409, invalid token → 401
