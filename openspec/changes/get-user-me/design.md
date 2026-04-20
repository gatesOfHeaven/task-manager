## Context

The project uses fasthttp with a typed `httplib.Request` / `httplib.Response` endpoint pattern. Authentication is handled by the `RequireAuth` middleware, which reads the `access_token` HttpOnly cookie (or `Authorization: Bearer` header), verifies the JWT, and stores an `*authlib.AuthUser{ID, Email}` in the request context under `"auth_user"`. A `GetUserByID` SQLC query already exists in `internal/db/`, so no new SQL is needed.

The `users` table has: `id`, `name`, `email`, `hashed_password`, `email_verified`, `created_at`. The endpoint must not expose sensitive fields (`hashed_password`, `email_verified`).

## Goals / Non-Goals

**Goals:**
- Expose `GET /api/v1/users/me` returning `{ id, name, email, created_at }` for the authenticated user
- Reuse `RequireAuth` middleware — no new auth logic
- Reuse the existing `GetUserByID` query — no new SQL

**Non-Goals:**
- Updating or patching user profile fields
- Returning `hashed_password`, `email_verified`, or OAuth-linked accounts

## Decisions

### Reuse `GetUserByID` query
The query already exists and returns the full user row. The handler selects only the fields needed for the response.

**Alternatives considered:** A dedicated `GetUserMe` query selecting only needed columns — rejected as unnecessary when the caller already owns the row filter.

### Add `UserMeResponse` to `internal/resources/schemas/user.go`
Keeps response shapes co-located. `created_at` is typed as `pgtype.Timestamptz` consistent with all other timestamp fields in this codebase.

### Use `RequireAuth` only (no membership or permission middleware)
This endpoint is scoped to the caller's own data — no organization or project context needed.

## Risks / Trade-offs

- **Stale name/email after profile update** → No caching applied; each call hits the DB.
- **`hashed_password` must not leak** → Mitigation: explicit response struct excludes it; never use `SELECT *` patterns in the handler.

## Migration Plan

- No schema changes required.
- Register new route and deploy. Rollback by removing route registration.
