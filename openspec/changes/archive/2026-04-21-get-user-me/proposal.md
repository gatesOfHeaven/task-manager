## Why

Authenticated clients need a way to fetch their own profile (id, name, email, created_at) without knowing their user ID in advance. There is currently no self-lookup endpoint; callers must rely on data embedded in the JWT, which does not include all fields.

## What Changes

- Add `GET /api/v1/users/me` endpoint
- Extract user identity from the JWT stored in the auth cookie / `Authorization: Bearer` header
- Look up the full user row from the `users` table using the ID from the token
- Return `{ id, name, email, created_at }`

## Capabilities

### New Capabilities

- `user-me`: Returns the authenticated user's own profile information

### Modified Capabilities

<!-- No existing specs are changing requirements -->

## Impact

- New route registered in `internal/endpoints/base.go` under Users section
- Reads from `users` table using the existing `GetUserByID` query
- Depends on existing `RequireAuth` middleware
- New response struct added to `internal/resources/schemas/user.go`
- No schema or migration changes required
