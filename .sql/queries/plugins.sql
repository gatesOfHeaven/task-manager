-- name: CreatePlugin :one
insert into plugins (owner, name, webhook_url, secret, scope)
values ($1, $2, $3, $4, $5)
returning *;

-- name: GetPluginByID :one
select * from plugins
where id         = $1
  and deleted_at is null;

-- name: ListPluginsByOwner :many
select * from plugins
where owner      = $1
  and deleted_at is null
order by created_at desc;

-- name: UpdatePlugin :one
update plugins
set name        = $2,
    webhook_url = $3,
    scope       = $4,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: RotatePluginSecret :one
update plugins
set secret     = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeletePlugin :one
update plugins
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
