# Documentation Module — Implementation Design

## Overview

A documentation module layered on top of the existing multi-tenant project system. Projects get a tree of directories and files (markdown). Every file edit records a snapshot with the editor identity — either a human user or an AI agent. The data model follows db normalization: the project↔directory binding is through a root directory (the one with `parent IS NULL`) rather than a foreign key on the `projects` table.

---

## Data Model

### Entities

```
project
  └── doc_directory (root, parent = NULL)
        └── doc_directory (child, parent = root.id)
              └── doc_directory (grandchild …)
        └── doc_file
              └── doc_file_snapshot (one per save, immutable)
```

### Enum: `doc_editor_type`

Identifies who produced a snapshot.

```
'user'      — a human project member
'ai'        — an AI assistant / LLM agent
```

### Table: `doc_directories`

| Column       | Type        | Notes                                      |
|-------------|-------------|--------------------------------------------|
| `id`        | uuid PK     | `gen_random_uuid()`                        |
| `project`   | uuid FK      | `→ projects.id ON DELETE CASCADE`          |
| `parent`    | uuid FK NULL | `→ doc_directories.id ON DELETE CASCADE`   |
| `name`      | text NOT NULL|                                            |
| `created_by`| uuid FK      | `→ users.id ON DELETE RESTRICT`            |
| `created_at`| timestamptz  | `default now()`                            |
| `updated_at`| timestamptz  | `default now()`                            |
| `deleted_at`| timestamptz  |                                            |

**Constraints:**
- Partial unique index: `UNIQUE (project) WHERE parent IS NULL AND deleted_at IS NULL` — enforces one root directory per project.

### Table: `doc_files`

| Column       | Type          | Notes                                      |
|--------------|---------------|--------------------------------------------|
| `id`         | uuid PK       | `gen_random_uuid()`                        |
| `directory`  | uuid FK       | `→ doc_directories.id ON DELETE CASCADE`   |
| `name`       | text NOT NULL |                                            |
| `content`    | text NOT NULL | `default ''` — current markdown content    |
| `created_by` | uuid FK       | `→ users.id ON DELETE RESTRICT`            |
| `created_at` | timestamptz   | `default now()`                            |
| `updated_at` | timestamptz   | `default now()`                            |
| `deleted_at` | timestamptz   |                                            |

### Table: `doc_file_snapshots`

Append-only. Never updated or soft-deleted; represents the full file content at a point in time.

| Column       | Type             | Notes                                         |
|--------------|------------------|-----------------------------------------------|
| `id`         | uuid PK          | `gen_random_uuid()`                           |
| `file`       | uuid FK          | `→ doc_files.id ON DELETE CASCADE`            |
| `content`    | text NOT NULL    | Full markdown at the time of the snapshot     |
| `editor_id`  | uuid NOT NULL    | UUID of the user or AI agent — not a FK (polymorphic) |
| `editor_type`| doc_editor_type  | `'user'` or `'ai'`                            |
| `created_at` | timestamptz      | `default now()`                               |

`editor_id` is intentionally not a hard FK because it must reference either `users.id` (for type `'user'`) or a future `ai_agents` table (for type `'ai'`). Referential integrity for the `user` case is enforced at the application layer via the middleware chain.

---

## Migration

### `000029_doc_module.up.sql`

```sql
do $$
begin
    create type doc_editor_type as enum ('user', 'ai');
exception
    when duplicate_object then null;
end $$;

create table if not exists doc_directories (
    id         uuid        primary key default gen_random_uuid(),
    project    uuid        not null references projects(id) on delete cascade,
    parent     uuid        references doc_directories(id) on delete cascade,
    name       text        not null,
    created_by uuid        not null references users(id) on delete restrict,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create unique index if not exists doc_directories_root_per_project
    on doc_directories (project)
    where parent is null and deleted_at is null;

create table if not exists doc_files (
    id         uuid        primary key default gen_random_uuid(),
    directory  uuid        not null references doc_directories(id) on delete cascade,
    name       text        not null,
    content    text        not null default '',
    created_by uuid        not null references users(id) on delete restrict,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create table if not exists doc_file_snapshots (
    id          uuid             primary key default gen_random_uuid(),
    file        uuid             not null references doc_files(id) on delete cascade,
    content     text             not null,
    editor_id   uuid             not null,
    editor_type doc_editor_type  not null,
    created_at  timestamptz      not null default now()
);
```

### `000029_doc_module.down.sql`

```sql
drop table if exists doc_file_snapshots;
drop table if exists doc_files;
drop table if exists doc_directories;
drop type  if exists doc_editor_type;
```

---

## SQL Queries

### `.sql/queries/doc_directories.sql`

```sql
-- name: CreateRootDirectory :one
insert into doc_directories (project, parent, name, created_by)
values ($1, null, $2, $3)
returning *;

-- name: CreateDirectory :one
insert into doc_directories (project, parent, name, created_by)
values ($1, $2, $3, $4)
returning *;

-- name: GetDirectoryByID :one
select * from doc_directories
where id         = $1
  and project    = $2
  and deleted_at is null;

-- name: GetRootDirectory :one
select * from doc_directories
where project    = $1
  and parent     is null
  and deleted_at is null;

-- name: ListDirectoriesByParent :many
select * from doc_directories
where parent     = $1
  and deleted_at is null
order by name asc;

-- name: GetDirectoryTree :many
-- Recursive CTE: returns the full subtree under a given root directory id.
with recursive tree as (
    select * from doc_directories
    where id         = $1
      and deleted_at is null
    union all
    select d.* from doc_directories d
    join tree t on d.parent = t.id
    where d.deleted_at is null
)
select * from tree;

-- name: UpdateDirectory :one
update doc_directories
set name       = $2,
    parent     = $3,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: SoftDeleteDirectory :exec
update doc_directories
set deleted_at = now()
where id         = $1
  and deleted_at is null;

-- name: DocDirectoryContext :one
-- Used by middleware to load directory + full project membership chain.
select
    sqlc.embed(d),
    sqlc.embed(p),
    sqlc.embed(m),
    sqlc.embed(r),
    sqlc.embed(o),
    sqlc.embed(u)
from doc_directories d
join projects        p on p.id = d.project
join project_members m on m.project = p.id
join project_roles   r on r.id = m.role
join organizations   o on o.id = p.organization
join users           u on u.id = m.user
where d.id           = $1
  and p.id           = $2
  and p.organization = $3
  and m.user         = $4
  and d.deleted_at   is null
  and p.deleted_at   is null
  and m.deleted_at   is null;
```

### `.sql/queries/doc_files.sql`

```sql
-- name: CreateFile :one
insert into doc_files (directory, name, content, created_by)
values ($1, $2, $3, $4)
returning *;

-- name: GetFileByID :one
select * from doc_files
where id         = $1
  and deleted_at is null;

-- name: ListFilesByDirectory :many
select * from doc_files
where directory  = $1
  and deleted_at is null
order by name asc;

-- name: UpdateFile :one
update doc_files
set name       = coalesce(sqlc.narg(name), name),
    content    = coalesce(sqlc.narg(content), content),
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: SoftDeleteFile :exec
update doc_files
set deleted_at = now()
where id         = $1
  and deleted_at is null;

-- name: DocFileContext :one
-- Used by middleware to load file + directory + full project membership chain.
select
    sqlc.embed(f),
    sqlc.embed(d),
    sqlc.embed(p),
    sqlc.embed(m),
    sqlc.embed(r),
    sqlc.embed(o),
    sqlc.embed(u)
from doc_files       f
join doc_directories d on d.id = f.directory
join projects        p on p.id = d.project
join project_members m on m.project = p.id
join project_roles   r on r.id = m.role
join organizations   o on o.id = p.organization
join users           u on u.id = m.user
where f.id           = $1
  and d.id           = $2
  and p.id           = $3
  and p.organization = $4
  and m.user         = $5
  and f.deleted_at   is null
  and d.deleted_at   is null
  and p.deleted_at   is null
  and m.deleted_at   is null;
```

### `.sql/queries/doc_file_snapshots.sql`

```sql
-- name: CreateSnapshot :one
insert into doc_file_snapshots (file, content, editor_id, editor_type)
values ($1, $2, $3, $4)
returning *;

-- name: ListSnapshotsByFile :many
select * from doc_file_snapshots
where file = $1
order by created_at desc;

-- name: GetSnapshotByID :one
select * from doc_file_snapshots
where id   = $1
  and file = $2;
```

---

## Middleware

### `internal/middlewares/doc_directory.go`

```go
// DocDirectoryMiddleware loads a doc_directory from path param {dirId},
// verifies membership, and provides: DocDirectory, Project, Organization,
// ProjectMember, ProjectRole, User into context.
var docDirectoryMiddleware = httplib.Middleware{
    ID:            "doc-directory",
    PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
    Handle: /* resolve DocDirectoryContext, httplib.Provide each entity */,
    OpenApi: /* doc path params */,
}

func DocDirectoryMiddleware() httplib.Middleware { return docDirectoryMiddleware }

// DocDirectoryPermissionMiddleware is a factory that additionally checks
// that the resolved ProjectRole.Permissions contains the required permission.
func DocDirectoryPermissionMiddleware(permission db.ProjectPermission) httplib.Middleware { … }
```

Path params struct:
```go
type DocDirectoryPathParams struct {
    OrgID     string `path:"orgId"     validate:"required,uuid"`
    ProjectID string `path:"projectId" validate:"required,uuid"`
    DirID     string `path:"dirId"     validate:"required,uuid"`
}
```

### `internal/middlewares/doc_file.go`

```go
// DocFileMiddleware loads a doc_file from path param {fileId},
// verifies membership, and provides: DocFile, DocDirectory, Project,
// Organization, ProjectMember, ProjectRole, User into context.
var docFileMiddleware = httplib.Middleware{
    ID:            "doc-file",
    PreRequisites: []httplib.Middleware{AuthInDBMiddleware},
    Handle: /* resolve DocFileContext, httplib.Provide each entity */,
    OpenApi: /* doc path params */,
}

func DocFileMiddleware() httplib.Middleware { return docFileMiddleware }

func DocFilePermissionMiddleware(permission db.ProjectPermission) httplib.Middleware { … }
```

Path params struct:
```go
type DocFilePathParams struct {
    OrgID     string `path:"orgId"     validate:"required,uuid"`
    ProjectID string `path:"projectId" validate:"required,uuid"`
    FileID    string `path:"fileId"    validate:"required,uuid"`
}
```

---

## Request / Response Schemas

File: `internal/resources/schemas/docs.go`

```go
// --- Directory ---

type CreateDirectoryBody struct {
    Name     string  `json:"name"     validate:"required,min=1,max=255"`
    ParentID *string `json:"parentId" validate:"omitempty,uuid"`
}

type UpdateDirectoryBody struct {
    Name     *string `json:"name"     validate:"omitempty,min=1,max=255"`
    ParentID *string `json:"parentId" validate:"omitempty,uuid"`
}

type DirectoryResponse struct {
    ID        string  `json:"id"`
    ProjectID string  `json:"projectId"`
    ParentID  *string `json:"parentId"`
    Name      string  `json:"name"`
    CreatedBy string  `json:"createdBy"`
    CreatedAt string  `json:"createdAt"`
    UpdatedAt string  `json:"updatedAt"`
}

type DirectoryTreeResponse struct {
    DirectoryResponse
    Children []DirectoryTreeResponse `json:"children"`
}

// --- File ---

type CreateFileBody struct {
    Name    string `json:"name"    validate:"required,min=1,max=255"`
    Content string `json:"content"`
}

type UpdateFileBody struct {
    Name    *string `json:"name"    validate:"omitempty,min=1,max=255"`
    Content *string `json:"content"`
}

type FileResponse struct {
    ID          string `json:"id"`
    DirectoryID string `json:"directoryId"`
    Name        string `json:"name"`
    Content     string `json:"content"`
    CreatedBy   string `json:"createdBy"`
    CreatedAt   string `json:"createdAt"`
    UpdatedAt   string `json:"updatedAt"`
}

// --- Snapshot ---

type SnapshotResponse struct {
    ID         string `json:"id"`
    FileID     string `json:"fileId"`
    Content    string `json:"content"`
    EditorID   string `json:"editorId"`
    EditorType string `json:"editorType"`
    CreatedAt  string `json:"createdAt"`
}
```

---

## Endpoints

Base path: `/api/v1/organizations/{orgId}/projects/{projectId}/docs`

### Directories

| Method   | Path                               | Handler struct                    | Middleware                                           |
|----------|------------------------------------|-----------------------------------|------------------------------------------------------|
| `POST`   | `/docs/directories`                | `CreateDirectoryEndpoint`         | `ProjectPermissionMiddleware(doc:write)`             |
| `GET`    | `/docs/directories/root`           | `GetRootDirectoryEndpoint`        | `ProjectMembershipMiddleware()`                      |
| `GET`    | `/docs/directories/{dirId}`        | `GetDirectoryEndpoint`            | `DocDirectoryMiddleware()`                           |
| `GET`    | `/docs/directories/{dirId}/tree`   | `GetDirectoryTreeEndpoint`        | `DocDirectoryMiddleware()`                           |
| `PUT`    | `/docs/directories/{dirId}`        | `UpdateDirectoryEndpoint`         | `DocDirectoryPermissionMiddleware(doc:write)`        |
| `DELETE` | `/docs/directories/{dirId}`        | `DeleteDirectoryEndpoint`         | `DocDirectoryPermissionMiddleware(doc:write)`        |

#### `CreateDirectoryEndpoint` notes
- If `parentId` is absent, this creates the root directory for the project (enforced by the unique partial index).
- Returns `409 Conflict` if a root already exists and `parentId` is missing.
- Returns `404 Not Found` if `parentId` is given but the parent doesn't exist in this project.

#### `DeleteDirectoryEndpoint` notes
- Soft-deletes cascade at SQL level (children directories, files) because the migration uses `ON DELETE CASCADE` — but children have their own `deleted_at`. A recursive soft-delete is preferred: update `deleted_at` for the subtree via `GetDirectoryTree` + batch update, rather than relying on hard cascade, to preserve audit history.

### Files

| Method   | Path                                              | Handler struct              | Middleware                                       |
|----------|---------------------------------------------------|-----------------------------|--------------------------------------------------|
| `POST`   | `/docs/directories/{dirId}/files`                 | `CreateFileEndpoint`        | `DocDirectoryPermissionMiddleware(doc:write)`    |
| `GET`    | `/docs/directories/{dirId}/files`                 | `ListFilesEndpoint`         | `DocDirectoryMiddleware()`                       |
| `GET`    | `/docs/files/{fileId}`                            | `GetFileEndpoint`           | `DocFileMiddleware()`                            |
| `PUT`    | `/docs/files/{fileId}`                            | `UpdateFileEndpoint`        | `DocFilePermissionMiddleware(doc:write)`         |
| `DELETE` | `/docs/files/{fileId}`                            | `DeleteFileEndpoint`        | `DocFilePermissionMiddleware(doc:write)`         |

#### `UpdateFileEndpoint` notes
- After updating the file row, **always** insert a `doc_file_snapshot` row inside the same transaction.
- Snapshot `editor_id` = resolved `db.User.ID`, `editor_type` = `'user'`.
- For AI edits, the caller supplies `X-Editor-Type: ai` and `X-Editor-Id: <agent-uuid>` headers (validated in the endpoint before inserting the snapshot).

### Snapshots

| Method | Path                                                        | Handler struct              | Middleware                |
|--------|-------------------------------------------------------------|-----------------------------|---------------------------|
| `GET`  | `/docs/files/{fileId}/snapshots`                            | `ListSnapshotsEndpoint`     | `DocFileMiddleware()`     |
| `GET`  | `/docs/files/{fileId}/snapshots/{snapshotId}`               | `GetSnapshotEndpoint`       | `DocFileMiddleware()`     |
| `POST` | `/docs/files/{fileId}/snapshots/{snapshotId}/restore`       | `RestoreSnapshotEndpoint`   | `DocFilePermissionMiddleware(doc:write)` |

#### `RestoreSnapshotEndpoint` notes
- Fetches the snapshot content.
- Calls `UpdateFile` to set `content` = snapshot content.
- Inserts a new snapshot with `editor_type = 'user'` (or `'ai'`) to record the restore action.
- The old snapshots are not deleted — the history stays intact.

---

## File Structure

```
.sql/
  migrations/
    000029_doc_module.up.sql
    000029_doc_module.down.sql
  queries/
    doc_directories.sql
    doc_files.sql
    doc_file_snapshots.sql

internal/
  endpoints/
    projects/
      docs/
        base.go                        ← shared path helpers, DTO mappers
        directories/
          base.go
          create.go
          get.go
          get_root.go
          tree.go
          list.go
          update.go
          delete.go
        files/
          base.go
          create.go
          get.go
          list.go
          update.go
          delete.go
          snapshots/
            list.go
            get.go
            restore.go
  middlewares/
    doc_directory.go
    doc_file.go
  resources/
    schemas/
      docs.go
```

All new endpoints are registered in `internal/endpoints/base.go` under the existing project-scoped registration block.

---

## Permissions

Reuse `db.ProjectPermission` enum. Add two new values:

```sql
alter type project_permission add value if not exists 'doc:read';
alter type project_permission add value if not exists 'doc:write';
```

Assign in the project role seed / role management:
- **Viewer** → `doc:read`
- **Member** → `doc:read`, `doc:write`
- **Admin / Owner** → `doc:read`, `doc:write`

The membership middleware already provides `ProjectRole` with its `Permissions` slice, so `DocDirectoryPermissionMiddleware` and `DocFilePermissionMiddleware` follow the exact same `slices.Contains` pattern as `ProjectPermissionMiddleware`.

---

## Snapshot Trigger Semantics

A snapshot is created on **every successful write** to a file's content, including:
- File creation (`CreateFileEndpoint`) — first snapshot with the initial content.
- File update (`UpdateFileEndpoint`) — snapshot per save.
- Snapshot restore (`RestoreSnapshotEndpoint`) — snapshot marking the restore.

The snapshot insert runs inside the same `dblib.Transaction` as the file update, so a failed snapshot never leaves the file row in an updated state without history.

---

## Implementation Order

1. Migration `000029` — schema + enum values for permissions.
2. SQL queries — `doc_directories.sql`, `doc_files.sql`, `doc_file_snapshots.sql`.
3. `make sqlc` — regenerate `internal/db`.
4. Schemas — `internal/resources/schemas/docs.go`.
5. Middleware — `doc_directory.go`, `doc_file.go`.
6. Endpoints — directories (CRUD + tree), then files (CRUD), then snapshots.
7. Registration in `internal/endpoints/base.go`.
8. Smoke-test each route group before moving to the next.
