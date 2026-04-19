# Task Manager API

Task Manager is a modular Go backend for multi-tenant project and task management. The codebase is organized for clear separation of concerns, endpoint-first delivery, and SQL-driven performance.

## Architecture Overview

The system is layered from transport to data access:

1. HTTP framework: `pkg/httplib`
2. API layer: `internal/endpoints`
3. Middleware and policy layer: `internal/middlewares`
4. Resource contracts: `internal/resources`
5. Integration adapters: `internal/integrations`
6. Data access layer: `.sql` + generated `internal/db`

Request/data flow:

1. A request enters an endpoint registered through `httplib`.
2. Middleware chain runs first (auth, context loading, permission checks, logging, CORS).
3. Middleware injects typed context values using `httplib.Provide`.
4. Endpoint stays thin, resolves context with `httplib.Resolve`, and orchestrates use case logic.
5. Data is fetched/updated through sqlc-generated queries from `.sql/queries`.
6. Typed response is returned through `httplib.Response`.

Dependency direction (high level):

- `internal/endpoints` depends on `internal/middlewares`, `internal/resources`, `internal/db`, `pkg/httplib`.
- `internal/middlewares` depends on `internal/integrations`, `internal/resources`, `internal/db`, `pkg/httplib`.
- `internal/integrations` depends on `pkg/*` utilities and external services.
- `internal/db` is generated from `.sql` and consumed by middleware/endpoints.
- `.sql` is the source of truth for query shape and performance.

This keeps concerns isolated:

- SQL handles joins, filtering, aggregation, and final data shape.
- Middleware handles cross-cutting policy and reusable context.
- Endpoints handle orchestration, not infrastructure or heavy business branching.

## Documentation

Read module documentation based on the task you are doing:

- SQL layer and query design rules: [`.sql/readme.md`](.sql/readme.md)
When to read: adding/changing queries, designing context queries, migrations, sqlc patterns.

- Package foundation overview: [`pkg/readme.md`](pkg/readme.md)
When to read: understanding cross-cutting utilities (`dblib`, `envlib`, `redislib`, `workerlib`, etc.).

- HTTP framework and middleware engine: [`pkg/httplib/readme.md`](pkg/httplib/readme.md)
When to read: endpoint contract shape, request binding/validation, response helpers, middleware chaining, DI.

- API schemas/DTO contracts: [`internal/resources/readme.md`](internal/resources/readme.md)
When to read: adding/changing request/response payloads, DTO mapping, auth cookie helpers.

- External service adapters: [`internal/integrations/readme.md`](internal/integrations/readme.md)
When to read: auth provider flows, token lifecycle, integration boundaries.

- Middleware policy and context design: [`internal/middlewares/readme.md`](internal/middlewares/readme.md)
When to read: authz checks, context injection, reusable guards, dependency ordering.

- Endpoint implementation rules: [`internal/endpoints/readme.md`](internal/endpoints/readme.md)
When to read: adding routes, keeping handlers thin, registration patterns, middleware composition.

## Development Workflow

Use endpoint-first delivery with SQL-optimized data access:

1. Start from endpoint use case in `internal/endpoints`.
2. Define or update request/response schemas in `internal/resources/schemas` (and DTOs if needed).
3. Write the SQL query in `.sql/queries` for the final data shape.
4. Prefer a single query with `JOIN`/CTE/aggregation over sequential calls.
5. Use `sqlc.embed(...)` when returning related entities.
6. Run sqlc generation to refresh typed DB code in `internal/db`.
7. Decide placement:
- Put reusable auth/context/permission/resource-loading logic in middleware.
- Keep endpoint as thin orchestration.
8. Use DI via `httplib.Provide` and `httplib.Resolve` to avoid refetch/recompute.
9. Register the endpoint in `internal/endpoints/base.go` with required middleware.

## Setup and Run

### Prerequisites

- Docker + Docker Compose
- Go toolchain
- `make`
- Migration CLI (`migrate`) and `sqlc` available where required by your workflow

### Environment

1. Copy environment file:

```bash
cp .env.example .env
```

2. Edit `.env` values for your local setup.

3. Ensure Docker network exists:

```bash
docker network create mynet
```

### Infrastructure

Start core services:

```bash
docker compose -f db-compose.yml up -d
docker compose -f auth-compose.yml up -d
docker compose -f app-compose.yml up
```

## Migrations

Use Make targets from `makefile`:

```bash
# Create a new migration file (sequential)
make migrate-1 name=add_column_to_tasks

# Apply all pending migrations
make migrate-up

# Roll back last migration
make migrate-down

# Show migration version
make migrate-version

# Roll back all migrations (destructive)
make migrate-drop
```

## SQLC Generation

```bash
make sqlc
# or
docker-compose -f app-compose.yml run --rm sqlc
```

Run this whenever you change SQL files under `.sql/queries` (or schema/migration changes that affect query types). It regenerates strongly typed DB access code in `internal/db` and keeps compile-time safety aligned with SQL.

## API Conventions

- All `json:"..."` tags on schema structs use **camelCase** (e.g. `statusId`, `startDate`, `createdAt`, `isDefault`). Never use `snake_case` for API-facing JSON fields.
- Exception: `gitlab.go` webhook structs keep `snake_case` to match GitLab's payload format.
- Path params use `camelCase` (e.g. `orgId`, `projectId`).
- Query params use `kebab-case` (e.g. `created-after`).

## Key Rules (For Developers and IDE Agents)

- Keep endpoints thin: parse input, resolve context, call query/service, return response.
- Prefer one optimized SQL query per use case when possible.
- Use `JOIN`, CTE, aggregation; avoid N+1 and sequential fetch chains.
- Use `sqlc.embed` for multi-entity query results.
- Move reusable auth/permission/context-loading logic to middleware.
- Use `httplib.Provide`/`httplib.Resolve` for dependency injection across the chain.
- Use `http.Method*` constants, not method strings.
- Do not duplicate logic across endpoint/middleware/SQL layers.
- Do not fetch data again in endpoints if middleware already resolved it.
- Keep module boundaries strict: transport in `httplib`, policy in middleware, data shape in SQL.

## Repository Pointers

- App entrypoint: [`main.go`](main.go)
- Endpoint registration: [`internal/endpoints/base.go`](internal/endpoints/base.go)
- SQL config: [`sqlc.yml`](sqlc.yml)
- Compose files: [`db-compose.yml`](db-compose.yml), [`auth-compose.yml`](auth-compose.yml), [`app-compose.yml`](app-compose.yml)
- Environment template: [`.env.example`](.env.example)
