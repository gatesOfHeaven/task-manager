-- name: CreateOAuthAccount :one
insert into oauth_accounts (user_id, provider, access_token)
values ($1, $2, $3)
returning *;

-- name: GetOAuthAccountByID :one
select * from oauth_accounts
where id = $1
  and deleted_at is null;

-- name: GetOAuthAccountByUserAndProvider :one
select * from oauth_accounts
where user_id    = $1
  and provider   = $2
  and deleted_at is null;

-- name: ListOAuthAccountsByUser :many
select * from oauth_accounts
where user_id    = $1
  and deleted_at is null
order by created_at desc;

-- name: UpdateOAuthAccountTokens :one
update oauth_accounts
set access_token  = $2,
    refresh_token = $3
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteOAuthAccount :one
update oauth_accounts
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
