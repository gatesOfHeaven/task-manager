# Endpoints Package

This package defines the HTTP API surface of the application.

> ⚠️ This README is intentionally **instruction-oriented**.
> For HTTP abstractions (Request/Response, Middleware, DI, validation, etc.), see:
> → `pkg/httplib/readme.md`

---

## Role in Architecture

`internal/endpoints` is responsible for:

* defining endpoint handlers (business-level HTTP logic)
* grouping endpoints by domain (`auth`, `organizations`, `projects`, etc.)
* registering routes in a single place (`base.go`)
* composing endpoint-specific middleware

Everything related to:

* request parsing
* validation
* middleware chaining
* response formatting

→ is handled by **`pkg/httplib`** and must NOT be reimplemented here.

---

## Key Principle

> Endpoint = thin orchestration layer over:
>
> * middleware (context, permissions, auth)
> * database queries
> * integrations

Endpoints **must not** contain complex infrastructure logic.

---

## How Endpoints Work

Each endpoint:

* implements `httplib.Endpoint[...]`
* receives already validated input
* can resolve dependencies from context via DI (`httplib.Resolve`)
* returns a typed `httplib.Response`

👉 Full details: `pkg/httplib/readme.md`

---

## Strict Rules for Implementing Endpoints

### 1. Use REST semantics

* Use correct HTTP methods:

  * `GET` → read
  * `POST` → create
  * `PUT/PATCH` → update
  * `DELETE` → delete
* Use constants instead of strings:

  ```go
  http.MethodPost // ✅
  "POST"          // ❌
  ```

---

### 2. Minimize SQL queries (VERY IMPORTANT)

> Prefer **ONE SQL query with joins** over multiple queries.

* Avoid:

  * N+1 queries
  * sequential selects
* Prefer:

  * `JOIN`
  * `WITH` (CTE)
  * aggregated queries

📌 SQL is managed via **sqlc**
→ see: `.sql/readme.md`

Bad:

```go
user := getUser(id)
org := getOrg(user.OrgID)
role := getRole(user.RoleID)
```

Good:

```sql
SELECT u.*, o.*, r.*
FROM users u
JOIN orgs o ON ...
JOIN roles r ON ...
WHERE u.id = $1;
```

---

### 3. Move logic to middlewares when possible

If logic is:

* reusable
* cross-cutting
* related to auth / permissions / resource loading

👉 it MUST be implemented as middleware

Examples:

* authentication
* permission checks
* loading entities (org, project, member, etc.)

---

### 4. Use DI instead of recomputing values

Use:

```go
httplib.Provide(ctx, value)
httplib.Resolve[T](ctx)
```

Instead of:

* re-querying DB
* recomputing values in handler

⚠️ Limitation:

> Only **one value per type** can be safely stored in context

So:

* avoid storing multiple `db.User`
* use wrapper structs if needed

---

### 5. Handlers must stay thin

Endpoint handler should:

* read input
* resolve dependencies
* call DB / service
* return response

Avoid:

* complex branching
* repeated logic
* manual validation

---

### 6. Use shared schemas

* Request/response structs → `internal/resources`
* Do NOT redefine DTOs inside endpoints

---

## Route Registration

All endpoints are registered in:

```
internal/endpoints/base.go
```

Helper:

```go
func set[P, Q, B, H, R any](
    r *router.Router,
    endpoint httplib.Endpoint[P, Q, B, H, R],
    mws ...httplib.Middleware,
)
```

This ensures:

* default middlewares are always applied
* consistent registration

---

## Middleware Usage Pattern

When adding an endpoint:

* always attach required middleware
* rely on middleware to:

  * validate access
  * load entities
  * inject context

Example:

```go
set(r,
    organizations.UpdateOrgEndpoint{},
    middlewares.OrganizationPermissionMiddleware(...),
)
```

Handler should assume:

* everything is already validated
* required data is already in context

---

## Adding a New Endpoint (Checklist)

1. Define request/response schemas in `internal/resources`
2. Implement endpoint struct in the correct domain folder
3. Use `http.Method*` constants
4. Write minimal handler logic
5. Ensure:

   * no duplicate queries
   * SQL is optimized (prefer joins)
6. Move reusable logic to middleware if applicable
7. Use DI (`Resolve`) instead of re-fetching data
8. Register endpoint in `base.go` using `set(...)`
9. Attach correct middleware

---

## Anti-Patterns (DO NOT DO)

- ❌ Multiple DB queries where one would suffice
- ❌ Business logic inside endpoints that belongs to middleware
- ❌ Manual request parsing or validation
- ❌ Using string HTTP methods
- ❌ Duplicating logic across endpoints
- ❌ Ignoring DI and re-fetching the same data

---

## Summary

* `endpoints` = orchestration layer
* `httplib` = infrastructure (see its README)
* `middlewares` = business guards + context
* `.sql` = source of truth for data access

Keep endpoints:

> thin, predictable, and SQL-efficient
