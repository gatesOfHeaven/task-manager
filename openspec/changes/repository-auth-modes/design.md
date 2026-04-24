## Context

The create-repository endpoint (`POST /api/v1/organizations/{orgId}/projects/{projectId}/repositories`) is the single point where a GitLab (or GitHub) repository is linked to a task-manager project. It currently requires a Personal Access Token (PAT) submitted in the request body, which is then stored in the DB and used as the webhook validation secret.

A parallel GitLab OAuth flow exists (`POST /api/v1/gitlab/connect` + `GET /api/v1/gitlab/projects`) that exchanges a Keycloak session for a GitLab OAuth token and stores it in an HttpOnly cookie. This flow ends there — users can list their GitLab projects but have no way to actually link one to a project. This design closes that gap.

The `GitLabService` struct already has both `PrivateToken` and `OAuthToken` fields, and `authHeaders()` picks the right one automatically. `FetchRepoInfoByID(int32)` also already exists and is the right call for the OAuth path (the user already selected a specific project from the list endpoint).

## Goals / Non-Goals

**Goals:**
- Unify PAT and OAuth repository creation into one endpoint with an `authType` discriminator.
- OAuth path reads the `gitlab_token` cookie and calls `FetchRepoInfoByID` — no body token needed.
- Make `repositories.secret_key` and `repositories.secret_expires_at` nullable to correctly represent OAuth-connected repos (no static secret).
- PAT path behavior is unchanged.

**Non-Goals:**
- Webhook support for OAuth-connected repos (no stable secret available).
- GitHub OAuth mode (only GitLab OAuth is supported by the existing cookie flow).
- OAuth token refresh or rotation logic.
- Retroactive webhook binding for OAuth repos via a follow-up upgrade flow.

## Decisions

### 1. Unified endpoint vs. separate endpoint

**Decision:** Extend the existing `create.go` endpoint with an `authType` field.

**Rationale:** Both modes produce the same outcome (a `Repository` row linked to a project) and share duplicate-detection and response logic. A second endpoint would duplicate this, and a client would need to know which endpoint to call before it knows the auth mode.

**Alternative considered:** New endpoint at `POST /repositories/oauth` — rejected because it splits identical business logic and adds client complexity.

---

### 2. Nullable columns vs. sentinel values for OAuth repos

**Decision:** DB migration to make `secret_key` and `secret_expires_at` nullable.

**Rationale:** `NULL` correctly expresses "this repo has no static secret." Sentinel values (empty string, far-future date) pollute the `secret_expires_at > now()` webhook-matching query and mislead anyone reading the schema.

**Alternative considered:** Store `""` and a far-future timestamp — rejected because it's semantically incorrect and could cause false matches in webhook validation queries.

---

### 3. Webhook binding for OAuth repos

**Decision:** Skip `BindWebhooks` entirely for OAuth-connected repos.

**Rationale:** GitLab webhooks require a stable, long-lived secret in the custom header for validation. An OAuth token is user-scoped and short-lived. Binding webhooks with it would create hooks that stop working when the token expires, with no recovery path.

**Alternative considered:** Require a separate webhook secret alongside the OAuth token — rejected as it negates the UX benefit of the OAuth flow.

---

### 4. `gitHostUrl` for OAuth mode

**Decision:** Default to `https://gitlab.com` internally; make the body field optional.

**Rationale:** The existing Keycloak-GitLab OAuth integration targets `gitlab.com`. Hard-coding in the OAuth branch avoids requiring the client to send redundant data.

**Note:** If self-hosted GitLab with Keycloak SSO is needed later, the field can be promoted to required without a breaking change.

---

### 5. Runtime validation vs. struct tags for conditional fields

**Decision:** Drop `validate:"required"` from conditionally-required fields in the struct; enforce at runtime inside the handler after checking `authType`.

**Rationale:** The `httplib` validation runs struct tags before the handler has a chance to inspect `authType`. Conditional validation cannot be expressed cleanly in struct tags with the current validator.

## Risks / Trade-offs

- **sqlc type change** → `secret_key` going from `string` to `pgtype.Text` (nullable) affects `CreateRepositoryParams` and all callers. Need to audit every place that writes or reads `SecretKey` from the DB. Mitigation: `make sqlc` regenerates the struct; compiler will surface all call sites.

- **Webhook gap for OAuth repos** → Users connecting via OAuth won't get push/MR event integration. Mitigation: document this limitation clearly in the API response or a future `isWebhookConfigured` field on `RepositoryResponse`.

- **Migration rollback** → The down migration for nullable columns must supply a `DEFAULT ''` and `DEFAULT now()` before re-applying `NOT NULL`, otherwise rows inserted as OAuth repos would block rollback. Include this in the down migration.

## Migration Plan

1. Write and apply `NNNNNN_repository_nullable_secret.up.sql`:
   ```sql
   alter table repositories
     alter column secret_key drop not null,
     alter column secret_expires_at drop not null;
   ```
2. Update `.sql/queries/repositories.sql` — `secret_key` parameter type becomes nullable-aware.
3. Run `make sqlc` to regenerate `internal/db`.
4. Update all Go callsites where `SecretKey string` was assumed non-null.
5. Update `create.go` handler with `authType` branching.
6. Update `CreateRepositoryBody` schema.

**Rollback:**
```sql
-- down migration
update repositories set secret_key = '' where secret_key is null;
update repositories set secret_expires_at = now() + interval '100 years' where secret_expires_at is null;
alter table repositories
  alter column secret_key set not null,
  alter column secret_expires_at set not null;
```

## Open Questions

- Should `RepositoryResponse` surface a `webhookConfigured bool` field so clients can inform users that push/MR events won't work for OAuth-connected repos? Currently the response gives no signal.
