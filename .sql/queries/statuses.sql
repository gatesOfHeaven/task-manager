-- name: CreateStatus :one
insert into statuses (created_by, organization, name, description)
values ($1, $2, $3, $4)
returning *;

-- name: GetStatusByID :one
select * from statuses
where id         = $1
  and deleted_at is null;

-- name: ListStatusesByOrganization :many
select * from statuses
where organization = $1
  and deleted_at   is null
order by created_at asc;

-- name: UpdateStatus :one
update statuses
set name        = $2,
    description = $3,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteStatus :one
update statuses
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;

-- name: CreateUserStatus :one
insert into statuses (created_by, user_id, name, description)
values ($1, $2, $3, $4)
returning *;

-- name: ListStatusesByUser :many
select * from statuses
where user_id   = $1
  and deleted_at is null
order by created_at asc;
