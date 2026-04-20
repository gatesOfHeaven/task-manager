## Context

The app uses PostgreSQL (via pgx/v5 + SQLC) and fasthttp. Auth is JWT-based. There is already a `GetUserByEmail` query for exact lookup and a `getUserByEmail` B-tree-friendly index implied by the unique constraint on `users.email`. The new endpoint follows the same handler pattern as existing endpoints under `internal/endpoints/`.

## Goals / Non-Goals

**Goals:**
- Prefix-based email autocomplete for any authenticated user
- Consistent with existing SQLC + fasthttp patterns
- No new infrastructure or dependencies

**Non-Goals:**
- Fuzzy / substring matching (prefix is sufficient for autocomplete UX)
- Searching by name
- Role or org-scoped filtering
- Pagination (10-result cap is enough for autocomplete)

## Decisions

**1. Prefix ILIKE over pg_trgm**

`WHERE email ILIKE $1 || '%'` anchors the pattern to the left — PostgreSQL can use the existing B-tree index on `email` (created by the unique constraint). `pg_trgm` would enable substring/fuzzy matching but adds an extension and a GIN index with no benefit for prefix-only autocomplete.

Alternative considered: `pg_trgm` with GIN index — rejected as premature; can be adopted later if UX requirements change.

**2. Index**

The `users.email` unique constraint already creates a B-tree index. No additional migration needed unless profiling reveals contention. Will verify in tasks.

**3. Response shape**

Return only `id`, `name`, `email`. Exclude `hashed_password`, `email_verified`, `created_at` — the caller only needs enough to display and identify the user.

**4. Auth**

Require a valid JWT (same middleware used on all protected routes). No additional scoping — any authenticated user can search all verified users. Unverified users are excluded from results (`email_verified = true`).

**5. Query limit**

Hard-coded `LIMIT 10` in SQL. Autocomplete doesn't need more, and it prevents large result set abuse.

## Risks / Trade-offs

- **Enumeration risk**: Any authed user can probe all emails by iterating prefixes → Mitigation: only verified emails are returned; rate limiting can be added at the Caddy proxy layer if needed
- **Case sensitivity**: ILIKE handles case-insensitive matching — `John` matches `john@acme.com`
- **Empty query**: If `email` param is empty or missing, return empty list (not an error)

## Migration Plan

1. Add `SearchUsersByEmail` to `users.sql` and regenerate SQLC
2. Add new endpoint file under `internal/endpoints/users/`
3. Register route in router
4. Deploy — no schema migration required (index already exists)

Rollback: remove route registration; no data changes to revert.
