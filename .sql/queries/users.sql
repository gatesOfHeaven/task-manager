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
  and id != $2
order by email
limit 10;

-- name: GetUserWithProjectMembershipByEmail :one
select
    sqlc.embed(u),
    sqlc.embed(p),
    sqlc.embed(m)
from users u
join project_members m
  on m.user = u.id and m.deleted_at is null
join projects p
  on p.id = m.project and p.deleted_at is null
where
  u.email = $1 and
  p.id = $2;