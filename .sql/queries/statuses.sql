-- name: CreateOrgStatus :one
insert into statuses (organization, name, description)
values ($1, $2, $3)
returning *;

-- name: CreateUserStatus :one
insert into statuses (created_by, name, description)
values ($1, $2, $3)
returning *;

-- name: ListSystemStatuses :many
select * from statuses
where is_default = true
  and deleted_at is null
order by created_at asc;

-- name: ListOrgStatuses :many
select s.* from statuses s
join status_preferences sp on sp.status_id = s.id and sp.org_id = $1
where s.deleted_at is null
order by sp.position asc;

-- name: ListUserStatuses :many
select s.* from statuses s
join status_preferences sp on sp.status_id = s.id and sp.user_id = $1
where s.deleted_at is null
order by sp.position asc;

-- name: ListOrgOwnedStatuses :many
select * from statuses
where organization = $1
  and deleted_at is null;

-- name: ListUserOwnedStatuses :many
select * from statuses
where created_by = $1
  and deleted_at is null;

-- name: GetStatusByID :one
select * from statuses
where id = $1
  and deleted_at is null;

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
where id         = $1
  and deleted_at is null
returning *;
