## 1. SQL Query

- [x] 1.1 Add `SearchUsersByEmail` query to `.sql/queries/users.sql` — `SELECT id, name, email FROM users WHERE email ILIKE $1 || '%' AND email_verified = true ORDER BY email LIMIT 10`
- [x] 1.2 Run `make sqlc` (or `sqlc generate`) to regenerate `internal/db/users.sql.go`

## 2. Schema

- [x] 2.1 Add `UserSearchQuery` struct to `internal/resources/schemas/user.go` (create file if it doesn't exist) with field `Email string \`query:"email"\``
- [x] 2.2 Add `UserSearchResponse` struct with fields `ID pgtype.UUID`, `Name string`, `Email string`

## 3. Endpoint

- [x] 3.1 Create `internal/endpoints/users/` directory and `search.go` file
- [x] 3.2 Implement `SearchUsersEndpoint` following the existing handler pattern: `GET /api/v1/users`, requires auth, reads `email` query param, calls `SearchUsersByEmail`, returns `[]schemas.UserSearchResponse`
- [x] 3.3 Return empty slice (not nil) when no results or empty query param

## 4. Router Registration

- [x] 4.1 Import `"task-manager/internal/endpoints/users"` in `internal/endpoints/base.go`
- [x] 4.2 Register `users.SearchUsersEndpoint{}` with `httplib.RegisterProtectedEndpoint` and `middleware.RequireAuth`

## 5. Verify

- [x] 5.1 Build the project (`go build ./...`) and confirm no compilation errors
- [x] 5.2 Manually test: `GET /api/v1/users?email=test` returns 200 with array; unauthenticated request returns 401; empty param returns empty array
