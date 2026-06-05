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
set name       = $2,
    content    = $3,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteFile :one
update doc_files
set deleted_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DocFileContext :one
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
  and p.id           = $2
  and p.organization = $3
  and m.user         = $4
  and f.deleted_at   is null
  and d.deleted_at   is null
  and p.deleted_at   is null
  and m.deleted_at   is null;
