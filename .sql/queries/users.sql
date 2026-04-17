-- name: CreateUser :one
insert into users (id, name, email)
values ($1, $2, $3)
returning *;

-- name: UpsertUser :one
insert into users (id, name, email)
values ($1, $2, $3)
on conflict (email) do update
  set name = excluded.name
returning *;

-- name: GetUserByID :one
select * from users
where id = $1;

-- name: GetUserByEmail :one
select * from users
where email = $1;

-- name: SearchUsersByEmail :many
select id, name, email from users
where email ilike $1 || '%'
  and email_verified = true
  and id != $2
order by email
limit 10;
