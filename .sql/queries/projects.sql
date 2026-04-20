-- name: CreateProject :one
insert into projects (organization, owner, name, description, code)
values ($1, $2, $3, $4, $5)
returning *;

-- name: IncrementProjectTaskCounter :one
update projects
set task_counter = task_counter + 1
where id = $1
returning task_counter;

-- name: GetProjectByID :one
select * from projects
where id         = $1
  and deleted_at is null;

-- name: ListProjectsByOrganization :many
select * from projects
where organization = $1
  and deleted_at   is null
order by created_at desc;

-- name: UpdateProject :one
update projects
set name        = $2,
    description = $3,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteProject :one
update projects
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;

-- name: ProjectContext :one
SELECT
  sqlc.embed(p),
  sqlc.embed(m),
  sqlc.embed(r),
  sqlc.embed(o),
  sqlc.embed(u)
FROM projects p
JOIN project_members m
  ON m.project = p.id
JOIN organizations o
  ON o.id = p.organization
JOIN project_roles r
  ON r.id = m.role
JOIN users u
  ON u.id = m.user
WHERE p.id             = $1
  AND p.organization   = $2
  AND m.user           = $3
  AND p.deleted_at IS NULL
  AND m.deleted_at IS NULL;
