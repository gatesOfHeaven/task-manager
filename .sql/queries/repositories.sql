-- name: CreateRepository :one
insert into repositories (
    project,
    githost_type,
    githost_url,
    internal_id,
    name,
    secret_key,
    secret_expires_at,
    default_branch
)
values ($1, $2, $3, $4, $5, sqlc.narg('secret_key'), sqlc.narg('secret_expires_at'), sqlc.narg('default_branch'))
returning *;

-- name: GetRepositoryByID :one
select * from repositories
where id         = $1
  and project    = $2
  and deleted_at is null;

-- name: RepositoryEventContext :one
select
  sqlc.embed(r),
  sqlc.embed(p)
from repositories r
join projects p
  on p.id = r.project
where r.internal_id  = $1
  and r.githost_type = $2
  and r.githost_url  = $3
  and r.secret_key   = $4
  and r.secret_expires_at > now()
  and r.deleted_at is null;

-- name: ListRepositoriesByProject :many
select * from repositories
where project    = $1
  and deleted_at is null
order by created_at desc;

-- name: ListActiveRepositoriesByProject :many
select * from repositories
where project           = $1
  and deleted_at        is null
  and secret_expires_at > now()
order by created_at desc;

-- name: ListExpiredRepositoriesByProject :many
select * from repositories
where project           = $1
  and deleted_at        is null
  and secret_expires_at <= now()
order by created_at desc;

-- name: UpdateRepository :one
update repositories
set githost_type      = $2,
    githost_url       = $3,
    internal_id       = $4,
    name              = $5,
    secret_key        = $6,
    secret_expires_at = $7,
    default_branch    = $8,
    updated_at        = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteRepository :one
update repositories
set deleted_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: RepositoryContext :one
select
    sqlc.embed(repo),
    sqlc.embed(p),
    sqlc.embed(m),
    sqlc.embed(r),
    sqlc.embed(o),
    sqlc.embed(u)
from repositories repo
join projects p
    on p.id = repo.project
join project_members m
    on m.project = p.id
join project_roles r
    on r.id = m.role
join organizations o
    on o.id = p.organization
join users u
    on u.id = m.user
where repo.id           = $1
  and repo.project      = $2
  and p.organization    = $3
  and m.user            = $4
  and repo.deleted_at   is null
  and p.deleted_at      is null
  and m.deleted_at      is null
  and r.deleted_at      is null
  and o.deleted_at      is null;
