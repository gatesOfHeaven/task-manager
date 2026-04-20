## 1. Response Schema

- [x] 1.1 Add `UserMeResponse` struct to `internal/resources/schemas/user.go` with fields `ID pgtype.UUID`, `Name string`, `Email string`, `CreatedAt pgtype.Timestamptz`

## 2. Endpoint Implementation

- [x] 2.1 Create `internal/endpoints/users/me.go` with `GetUserMeEndpoint` struct
- [x] 2.2 Implement `GetPath()` → `/api/v1/users/me`, `GetMethod()` → `GET`, `GetSummary()`
- [x] 2.3 In `Handle`: extract `authUser` from `req.Ctx.UserValue("auth_user")`, parse user ID as UUID
- [x] 2.4 Call `GetUserByID(ctx, userID)` and map result to `UserMeResponse`
- [x] 2.5 Return HTTP 200 with user data; return HTTP 404 if user not found

## 3. Route Registration

- [x] 3.1 Register `GetUserMeEndpoint{}` in `internal/endpoints/base.go` under Users section using `RegisterProtectedEndpoint` with `middleware.RequireAuth`
