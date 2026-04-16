# internal/middlewares

## Overview

`internal/middlewares` defines the HTTP middleware layer for the Task Manager API.

It is responsible for:

- Cross-cutting request processing (`CORS`, request/response logging)
- Authentication bootstrap (extract token, validate user)
- Authorization checks at organization/project/task scopes
- Loading and propagating DB-backed request context (current user, org, role, project, member)

In the overall architecture, endpoint handlers focus on business logic while this package enforces access policy and prepares context values that handlers can safely consume.

## Core concepts

### `httplib.Middleware` as the building block

Every middleware in this package is an `httplib.Middleware` with:

- `ID`: unique middleware identifier
- `PreRequisites`: dependency middlewares that must run first
- `Handle(ctx, next)`: execution logic
- `OpenApi(op)`: optional operation-level OpenAPI annotations

`pkg/httplib` resolves dependencies topologically, so middleware order is declarative rather than manually chained.

### Typed request parsing and context propagation

Middlewares use `httplib.NewRequest[...]` to parse path/header/cookie inputs and validate them.

Computed values are stored in request context via `httplib.Provide(ctx, value)` and read later with `httplib.Resolve[T](ctx)`. This enables type-safe handoff between middlewares and endpoints.

## Architecture and design

### 1) Global default middleware stack

`WithDefaultMiddlewares` prepends:

- `CORSSMiddleware`
- `LogActivityMiddleware`

to every endpoint-specific middleware list.

This is applied centrally from `internal/endpoints/base.go` via the `set(...)` helper, so defaults are consistent across all routes.

### 2) Layered auth and authorization

Authorization is composed in layers:

1. Identity (`authMiddleware`) validates JWT from cookie (`access_token`) or `Authorization: Bearer ...` header.
2. User materialization (`AuthInDBMiddleware`) ensures authenticated user exists in DB and provides DB user model.
3. Resource permission middleware (organization/project/role/member/task) loads resource context and checks permission enums from `internal/db`.

Each layer declares prerequisites instead of relying on route authors to remember ordering.

### 3) Policy + context together

Permission middlewares do not only allow/deny. On success they also provide fetched domain objects (for example `Organization`, `OrganizationRole`, `Project`, `ProjectMember`) into context for downstream handlers.

This avoids duplicate DB queries in endpoint handlers.

## Key components

### Base and defaults

- `WithDefaultMiddlewares(middlewares []httplib.Middleware) []httplib.Middleware`
  - Adds package-wide defaults (`cors`, logging) before endpoint-specific middlewares.

### Cross-cutting middlewares

- `CORSSMiddleware`
  - Reflects `Origin` and sets credential-compatible CORS headers.
  - Handles preflight `OPTIONS` with `204 No Content`.
- `LogActivityMiddleware`
  - Logs incoming method/path/body and outgoing status/body.

### Authentication middlewares

- `authMiddleware` (internal)
  - Validates access token and provides authenticated `dtos.UserDTO`.
  - Adds OpenAPI security requirement (`BearerAuth`).
- `AuthInDBMiddleware`
  - Depends on `authMiddleware`.
  - Loads DB user by authenticated ID; creates it on first login; provides DB user.

### Organization middlewares

- `OrganizationPermissionMiddleware(permission db.OrgPermission)`
  - Validates `orgId`, loads organization context for current user, checks org-level permission.
  - Provides organization, role, and user context.
- `OrganizationRolePermissionMiddleware(permission db.OrgRolesPermission)`
  - Validates `orgId` + `roleId`, checks role-management permission in org role context.
- `OrganizationMemberInvitationPermissionMiddleware(permission db.OrgMembersPermission)`
  - Checks member-management permission on caller's org role.
- `OrganizationMemberPermissionMiddleware(permission db.OrgMembersPermission)`
  - Extends invitation-level check with `memberId` subject lookup and subject-aware constraints.

### Project and task middlewares

- `ProjectPermissionMiddleware(permission db.ProjectPermission)`
  - Validates `orgId` + `projectId`, loads project context, checks project-level permission.
  - Provides project, organization, role, member, and user context.
- `ProjectTaskPermissionMiddleware(permission db.TaskPermission)`
  - Depends on project read access, then checks task permission from resolved `db.ProjectRole`.

## Usage examples

### Apply middleware to endpoints

```go
// internal/endpoints/base.go
set(r, organizations.GetOrgEndpoint{}, middlewares.OrganizationPermissionMiddleware(db.OrgPermissionOrgRead))
set(r, projects.UpdateProjectEndpoint{}, middlewares.ProjectPermissionMiddleware(db.ProjectPermissionProjectUpdate))
set(r, users.GetUserMeEndpoint{}, middlewares.AuthInDBMiddleware)
```

All of these also receive default CORS + logging via `WithDefaultMiddlewares` in the shared `set(...)` helper.

### Build a permission-specific middleware

```go
mw := middlewares.OrganizationMemberPermissionMiddleware(db.OrgMembersPermissionMembersDelete)
set(r, orgmembers.DeleteMemberEndpoint{}, mw)
```

This automatically enforces prerequisite auth/org checks before the member-subject check runs.

### Access values populated by middleware

```go
func handler(ctx *fasthttp.RequestCtx) {
    project := httplib.Resolve[db.Project](ctx)
    member := httplib.Resolve[db.ProjectMember](ctx)
    _ = project
    _ = member
}
```

Only resolve values guaranteed by the middleware chain attached to that endpoint.

## Notes

- Middleware IDs must remain unique because dependency resolution deduplicates/explores by `ID`.
- `Resolve[T]` performs a type assertion; it will panic if `T` was not provided in the current chain.
- Keep `OpenApi` path parameter docs in sync for middlewares that parse path params.
