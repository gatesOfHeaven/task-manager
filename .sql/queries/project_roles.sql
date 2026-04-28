-- name: CreateProjectRole :one
insert into project_roles (project, name, permissions, task_permissions, repository_permissions, pr_permissions)
values ($1, $2, $3, $4, $5, $6)
returning *;

-- name: GetProjectRoleByID :one
select * from project_roles
where id         = $1
  and deleted_at is null;

-- name: ListProjectRoles :many
select * from project_roles
where project    = $1
  and deleted_at is null
order by created_at desc;

-- name: UpdateProjectRole :one
update project_roles
set name                   = $2,
    permissions            = $3,
    task_permissions       = $4,
    repository_permissions = $5,
    pr_permissions         = $6,
    updated_at             = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteProjectRole :one
update project_roles
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
