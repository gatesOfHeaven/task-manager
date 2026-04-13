-- name: CreateProjectMember :one
insert into project_members (project, "user", role, status)
values ($1, $2, $3, $4)
returning *;

-- name: GetProjectMemberByID :one
select * from project_members
where id         = $1
  and deleted_at is null;

-- name: GetProjectMember :one
select * from project_members
where project    = $1
  and "user"     = $2
  and deleted_at is null;

-- name: ListProjectMembers :many
select * from project_members
where project    = $1
  and deleted_at is null
order by created_at desc;

-- name: ListProjectMembersWithDetails :many
select
    pm.id,
    pm.project,
    pm.status,
    pm.created_at,
    u.id         as user_id,
    u.name       as user_name,
    u.email      as user_email,
    r.id         as role_id,
    r.name       as role_name,
    r.permissions,
    r.task_permissions
from project_members pm
join users         u on u.id = pm."user"
join project_roles r on r.id = pm.role
where pm.project    = $1
  and pm.deleted_at is null
order by pm.created_at desc;

-- name: ListProjectMembersByStatus :many
select * from project_members
where project    = $1
  and status     = $2
  and deleted_at is null
order by created_at desc;

-- name: UpdateProjectMemberRole :one
update project_members
set role       = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: UpdateProjectMemberStatus :one
update project_members
set status     = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteProjectMember :one
update project_members
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
