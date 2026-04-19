-- name: CreateOrgTag :one
insert into tags (organization_id, name, color)
values ($1, $2, $3)
returning *;

-- name: CreateUserTag :one
insert into tags (user_id, name, color)
values ($1, $2, $3)
returning *;

-- name: ListOrgTags :many
select * from tags
where organization_id = $1
  and deleted_at is null
order by created_at desc;

-- name: ListUserTags :many
select * from tags
where user_id = $1
  and deleted_at is null
order by created_at desc;

-- name: GetTagByID :one
select * from tags
where id = $1
  and deleted_at is null;

-- name: UpdateTag :one
update tags
set name  = $2,
    color = $3
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteTag :one
update tags
set deleted_at = now()
where id         = $1
  and deleted_at is null
returning *;
