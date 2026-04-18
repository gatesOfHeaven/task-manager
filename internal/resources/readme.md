# internal/resources

## Overview

`internal/resources` defines the API-facing data contracts used by the HTTP layer.

It provides:

- `schemas`: request/response payload types bound by `httplib.Request` and returned in `httplib.Response`.
- `dtos`: transport-friendly domain DTOs shared between integrations, middleware, and endpoints.
- `utils`: HTTP-specific helpers used by endpoints (currently auth cookie management).

In this codebase, handlers in `internal/endpoints` depend on this package for strongly typed input/output models, while integrations and middleware use DTOs to pass authenticated user data through request context.

## Core Concepts

## 1) Schemas as API contracts

- Schema structs declare where data comes from via tags:
	- `json:"..."` for request/response bodies
	- `query:"..."` for query params
	- `path:"..."` for path params
	- `cookie:"..."` for cookie/header binding
- Alias naming rules (for tag values):
	- Path params: use `camelCase` (for example `orgId`, `projectId`, `memberId`).
	- Body fields: use `camelCase` via `json:"..."` tags (for example `statusId`, `startDate`, `createdAt`). **Never use `snake_case` for API-facing json tags.**
	- Query params: use `kebab-case` (for example `created-after`).
	- Header params: use `kebab-case` (for example `x-request-id`).
- Exception: `gitlab.go` webhook structs use `snake_case` because they must match GitLab's payload format exactly — do not change those.
- Validation rules are colocated in `validate:"..."` tags (for example `required`, `uuid`, `email`).
- Schemas intentionally use API field names (camelCase) even when DB or external systems use a different shape.

## 2) DTOs as cross-layer transfer objects

- `dtos.UserDTO` is the authenticated user model passed from auth integration to middleware and handlers.
- `dtos.Token` models bearer token data used in auth and refresh flows.
- DTO helper methods (`GetName`, `GetUUID`, `ExpiresInDuration`) reduce repeated conversion logic at call sites.

## 3) Resource-level HTTP utilities

- `utils/cookies.go` centralizes token cookie behavior (`access_token`, `refresh_token`).
- Endpoints call these helpers rather than re-implementing cookie flags and expiration logic.

## Architecture And Design

- Contract-first endpoint design:
	- Endpoint handlers are generic over typed request parts, e.g. `httplib.Request[Path, Query, Body, Headers]`.
	- This keeps binding/validation explicit and consistent.
- Clear separation of concerns:
	- `internal/resources` contains only contracts/helpers, not business logic.
	- External auth communication and token verification live in `internal/integrations/auth.go`.
- Context propagation through typed DTOs:
	- Auth middleware resolves token -> `dtos.UserDTO`, then stores it in request context.
	- Downstream middleware/handlers read it via `httplib.Resolve[dtos.UserDTO](ctx)`.
- API consistency improvements visible in current code:
	- Field names are standardized toward camelCase (`roleId`, `createdAt`, etc.).
	- UUID validation is applied on critical IDs in member/project path and body contracts.

## Key Components

## `dtos`

- `UserDTO`
	- Fields: identity/profile values from auth claims.
	- Methods:
		- `GetName() string`: builds full display name.
		- `GetUUID() pgtype.UUID`: parses string ID to DB UUID type.
- `Token`
	- Fields: token `Type`, `ExpiresIn`, `Value`.
	- Method:
		- `ExpiresInDuration() time.Duration`: converts TTL to duration for cookie max-age usage.

## `schemas`

- `auth.go`
	- `AuthReqBody`: OTP/code exchange request.
	- `AuthResponse`: access token, refresh token, and user payload.
	- `RefreshTokenReqHeaders`: cookie-bound refresh token input.
- `organization.go`
	- Organization invite/member/role request contracts.
	- Organization/member/role response DTOs with API-shaped field names.
- `project.go`
	- Project/member/role request and response contracts.
	- Path param contracts for org/project/member/role routing.
- `gitlab.go`
	- Large webhook payload contracts for push and merge request events.
- `user.go`
	- User search query/response and current-user response contracts.

## `utils`

- Cookie constants:
	- `AccessTokenCookie = "access_token"`
	- `RefreshTokenCookie = "refresh_token"`
- Cookie helpers:
	- `SetAccessTokenCookie`, `SetRefreshTokenCookie`
	- `ClearAccessTokenCookie`, `ClearRefreshTokenCookie`

## Usage Examples

### Auth endpoint request/response binding

```go
func (e AuthByOTPEndpoint) Handle(
		req httplib.Request[pkg.None, pkg.None, schemas.AuthReqBody, pkg.None],
) httplib.Response[schemas.AuthResponse] {
		accessToken, refreshToken, _ := integrations.AuthService.GetJwtPairByAuthCode(req.Body.Code)

		utils.SetAccessTokenCookie(req.Ctx, accessToken.Value, accessToken.ExpiresInDuration())
		utils.SetRefreshTokenCookie(req.Ctx, refreshToken.Value, refreshToken.ExpiresInDuration())

		return httplib.Response[schemas.AuthResponse]{
				StatusCode: http.StatusOK,
				Data: schemas.AuthResponse{
						AccessToken:  accessToken,
						RefreshToken: refreshToken,
						User:         user,
				},
		}
}
```

### Cookie-bound refresh token input

```go
func (e RefreshTokensEndpoint) Handle(
		req httplib.Request[pkg.None, pkg.None, pkg.None, schemas.RefreshTokenReqHeaders],
) httplib.Response[schemas.AuthResponse] {
		return doRefresh(req.Headers.RefreshToken)
}
```

### Context user DTO consumption in middleware

```go
me := httplib.Resolve[dtos.UserDTO](ctx)
dbUserID := me.GetUUID()
displayName := me.GetName()
```

### Schema-driven member creation payload

```go
type CreateOrgMemberBody struct {
		UserID string `json:"userId" validate:"required,uuid"`
		RoleID string `json:"roleId" validate:"required,uuid"`
}
```

## Practical Notes

- Treat `schemas` as the source of truth for external API shape.
- Prefer adding conversion helpers to `dtos` when the same parsing/mapping logic appears in multiple handlers.
- Keep business logic and external HTTP calls outside this package; keep this package focused on contracts and lightweight transport helpers.
