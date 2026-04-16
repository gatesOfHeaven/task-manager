# SQL Layer Documentation

This directory contains the database schema, migrations, and SQL query definitions for the application.

> ⚠️ This layer is **endpoint-driven**.
> SQL is written to support конкретную функциональность API, а не “впрок”.

---

## Core Principle: Endpoint-First SQL

> Queries are created **only when required by endpoints**.

* No “generic repository queries”
* No unused abstractions
* Each query must correspond to a real use case in `internal/endpoints`

Workflow:

1. Endpoint requirement appears
2. Define required data shape
3. Write **single optimized SQL query**
4. Generate code via `sqlc`
5. Use directly in endpoint or middleware

---

## Directory Structure

```
.sql/
├── schema.sql
├── init.sql
├── migrations/
└── queries/
```

---

## Query Design Rules (CRITICAL)

### 1. Prefer ONE query over MANY

> Always try to fetch all required data in a **single query**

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
JOIN organizations o ON o.id = u.organization
JOIN roles r ON r.id = u.role
WHERE u.id = $1;
```

---

### 2. Use `JOIN`, `CTE`, aggregation

* `JOIN` → for related entities
* `WITH` → for complex logic
* `GROUP BY` → for aggregations

Avoid:

* sequential queries
* N+1 patterns

---

### 3. Use `sqlc.embed` for structured results

> Preferred way to return multiple entities

```sql
SELECT
  sqlc.embed(u),
  sqlc.embed(o),
  sqlc.embed(r)
FROM users u
JOIN organizations o ON ...
JOIN roles r ON ...
```

Benefits:

* clean Go structs
* no manual mapping
* strongly typed nested results

---

### 4. Design queries for final shape

Do NOT:

* fetch partial data and “complete it later”

Instead:

* design query to match **final response needs**

---

### 5. Context Queries (Preferred Pattern)

Used for:

* authorization
* middleware context injection

Example:

```sql
-- name: OrganizationContext :one
SELECT
  sqlc.embed(o),
  sqlc.embed(m),
  sqlc.embed(r),
  sqlc.embed(u)
FROM organizations o
JOIN organization_members m ON ...
JOIN organization_roles r ON ...
JOIN users u ON ...
WHERE o.id = $1 AND m.user = $2;
```

👉 Used in middleware → injected into context → reused in endpoint

---

## Interaction with Endpoints

Endpoints MUST:

* call **minimal number of queries (ideally 1)**
* rely on SQL for:

  * joins
  * filtering
  * aggregation

Endpoints MUST NOT:

* compose data from multiple queries
* re-fetch entities already available in context

📌 See: `internal/endpoints/readme.md`

---

## Interaction with Middlewares

Middlewares may:

* execute **context queries**
* inject results via DI (`httplib.Provide`)

Endpoints then:

* use `httplib.Resolve` instead of querying again

---

## Schema Overview

### Core Entity Model

**Organizations**

* Multi-tenant root entity
* Soft-deleted via `deleted_at`

**Projects**

* Belong to organization
* Have independent roles/members

**Users**

* Global identity
* Linked via memberships

**Roles**

* Organization roles
* Project roles

**Members**

* Org/project membership
* Status tracking

**Tasks**

* Project-scoped
* Assignments, tags, statuses

**Integrations**

* PRs, reviews, plugins, etc.

---

## Key Design Patterns

### 1. Soft Deletes

All entities include an optional `deleted_at` timestamp:

```sql
-- Standard query pattern: filter out deleted records
SELECT * FROM organizations
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- Deletion: set timestamp instead of removing row
UPDATE organizations SET deleted_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- Recovery: clear timestamp
UPDATE organizations SET deleted_at = NULL
WHERE id = $1;
```

**Benefits:**
- Historical data preserved for auditing
- Safe recovery of accidentally deleted records
- Referential integrity maintained

---

### 2. Context Queries

> Core building block for middleware-driven architecture

* Combine:

  * entity
  * actor
  * role
  * permissions

* Always return **complete context**

---

### 3. Permission Model

Permissions are stored as PostgreSQL arrays:

```sql
-- Organization role with multiple permission types
CREATE TABLE organization_roles (
  id uuid PRIMARY KEY,
  organization uuid NOT NULL,
  name text NOT NULL,
  org_permissions org_permission[] DEFAULT '{}',
  members_permissions member_permission[] DEFAULT '{}',
  roles_permissions role_permission[] DEFAULT '{}',
  ...
);

-- Permission values (PostgreSQL enums)
CREATE TYPE org_permission AS ENUM (
  'org:read', 'org:update', 'org:delete',
  'org:invite', 'org:view_audit'
);

-- Query with permission check
SELECT * FROM organization_roles
WHERE organization = $1
AND org_permissions @> array['org:update']::org_permission[];
```

**Benefits:**
- No join table needed for many-to-many relationships
- Efficient queries with `@>` (contains) operator
- Type-safe with PostgreSQL enums

---

### 4. Status Tracking

Members support multiple status values for onboarding workflow:

```sql
-- Organization member with status
CREATE TABLE organization_members (
  ...
  status membership_status DEFAULT 'active', -- active, inactive, invited
  ...
);

-- Support for role changes without updating entire record
-- name: UpdateOrganizationMember :one
UPDATE organization_members
SET role   = $2,
    status = $3,
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;
```

---

## SQLC Code Generation

```bash
make sqlc
```

### Guidelines

* Every query must have:

  * clear name
  * clear purpose
* Prefer:

  * `:one` for single entity
  * `:many` only when necessary

---

## Migration Management

### Versioning

Migrations follow `NNNNNN_description.up/down.sql` format:
```
000001_init_schema.up.sql           -- Create initial schema
000001_init_schema.down.sql         -- Rollback
000002_add_user_table.up.sql        -- Add new table
000002_add_user_table.down.sql      -- Remove table
```

### Commands

```bash
# Create new migration
make migrate-create name=add_column_to_tasks

# Apply all pending migrations
make migrate-up

# Rollback one migration
make migrate-down

# Show current version
make migrate-version

# Rollback everything
make migrate-drop
```

---

## Performance Guidelines

### 1. Avoid N+1

Never:

* query inside loops
* fetch related data separately

---

### 2. Index for real queries

Indexes must reflect:

* actual WHERE clauses
* actual JOIN conditions

---

### 3. Always filter soft-deleted rows

```sql
WHERE deleted_at IS NULL
```

---

## Common Patterns

### Batch Insert with Conflict Resolution

```sql
-- Insert or update on conflict
-- name: UpsertOAuthAccount :one
INSERT INTO oauth_accounts (id, user_id, provider, external_id, ...)
VALUES ($1, $2, $3, $4, ...)
ON CONFLICT (provider, external_id) DO UPDATE
SET user_id = EXCLUDED.user_id,
    updated_at = now()
RETURNING *;
```

### Aggregation Query

```sql
-- Count tasks by status
-- name: CountTasksByStatus :many
SELECT status, COUNT(*) as count
FROM tasks
WHERE project = $1 AND deleted_at IS NULL
GROUP BY status;
```

### Relationship Traversal

```sql
-- Get all members of a user's organizations
-- name: ListUserOrganizations :many
SELECT DISTINCT o.*
FROM organizations o
JOIN organization_members m ON m.organization = o.id
WHERE m.user = $1
  AND m.deleted_at IS NULL
  AND m.status = 'active'
  AND o.deleted_at IS NULL
ORDER BY o.created_at DESC;
```

---

## Anti-Patterns (DO NOT DO)

- ❌ Writing queries “just in case”
- ❌ Splitting one logical query into multiple DB calls
- ❌ Returning incomplete data and patching in Go
- ❌ Ignoring `sqlc.embed` when joining entities
- ❌ Duplicating queries across files

---

## Summary

* SQL is **driven by endpoints**
* Prefer **1 query = 1 use case**
* Use `JOIN` + `sqlc.embed` aggressively
* Push complexity into SQL, not Go
* Middlewares reuse context queries
