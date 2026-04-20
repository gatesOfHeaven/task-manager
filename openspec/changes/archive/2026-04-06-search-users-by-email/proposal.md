## Why

When inviting members to an organization or project, users have no way to look up other users by email — they'd need to know the exact email upfront. A search/autocomplete endpoint solves this by letting any authenticated user find accounts by email prefix.

## What Changes

- New `GET /users?email=<prefix>` endpoint returning a list of matching users (id, name, email)
- New `SearchUsersByEmail` SQL query using `ILIKE` prefix matching, limited to 10 results
- New B-tree index on `users.email` (if not already present via unique constraint)
- Response intentionally excludes sensitive fields (hashed_password, email_verified)

## Capabilities

### New Capabilities
- `user-search`: Search users by email prefix for autocomplete; accessible to any authenticated user

### Modified Capabilities
<!-- none -->

## Impact

- **API**: New endpoint `GET /users?email=` on the existing fasthttp router
- **Database**: One new SQLC query in `users.sql`; one migration for index (if needed)
- **Auth**: Requires valid JWT — no role/org scoping
- **Dependencies**: None — no new infrastructure
