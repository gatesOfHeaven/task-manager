-- name: CreateProject :one
insert into projects (organization, owner, name, description)
values ($1, $2, $3, $4)
returning *;

-- name: GetProjectByID :one
select * from projects
where id         = $1
  and deleted_at is null;

-- name: ListProjectsByOrganization :many
select * from projects
where organization = $1
  and deleted_at   is null
order by created_at desc;

-- name: ListProjectsByOwner :many
select * from projects
where owner      = $1
  and deleted_at is null
order by created_at desc;

-- name: UpdateProject :one
update projects
set name        = $2,
    description = $3,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: UpdateProjectOwner :one
update projects
set owner      = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteProject :one
update projects
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
