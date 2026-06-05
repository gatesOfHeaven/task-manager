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

-- name: ListDirectoriesByProject :many
select * from doc_directories
where project    = $1
  and deleted_at is null
order by name asc;

-- name: UpdateDirectory :one
update doc_directories
set name       = $2,
    parent     = $3,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteDirectory :one
update doc_directories
set deleted_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: SoftDeleteDirectoryTree :exec
with recursive subtree as (
    select id from doc_directories
    where id = $1 and deleted_at is null
    union all
    select d.id from doc_directories d
    join subtree s on d.parent = s.id
    where d.deleted_at is null
),
deleted_dirs as (
    update doc_directories
    set deleted_at = now()
    where id in (select id from subtree)
    returning id
)
update doc_files
set deleted_at = now()
where directory in (select id from deleted_dirs)
  and deleted_at is null;

-- name: DocDirectoryContext :one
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
