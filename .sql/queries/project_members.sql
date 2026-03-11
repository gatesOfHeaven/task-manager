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
