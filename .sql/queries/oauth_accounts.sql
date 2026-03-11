-- name: CreateOAuthAccount :one
insert into oauth_accounts (user_id, provider, provider_user_id, access_token, refresh_token)
values ($1, $2, $3, $4, $5)
returning *;

-- name: GetOAuthAccountByID :one
select * from oauth_accounts
where id = $1
  and deleted_at is null;

-- name: GetOAuthAccountByProvider :one
select * from oauth_accounts
where user_id          = $1
  and provider         = $2
  and provider_user_id = $3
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
