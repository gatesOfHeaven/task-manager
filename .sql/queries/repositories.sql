-- name: CreateRepository :one
insert into repositories (owner, project, external_id, name)
values ($1, $2, $3, $4)
returning *;

-- name: GetRepositoryByID :one
select * from repositories
where id         = $1
  and deleted_at is null;

-- name: GetRepositoryByExternalID :one
select * from repositories
where external_id = $1
  and deleted_at  is null;

-- name: ListRepositoriesByOwner :many
select * from repositories
where owner      = $1
  and deleted_at is null
order by created_at desc;

-- name: ListRepositoriesByProject :many
select * from repositories
where project    = $1
  and deleted_at is null
order by created_at desc;

-- name: UpdateRepository :one
update repositories
set name       = $2,
    project    = $3
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteRepository :one
update repositories
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
