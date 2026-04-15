-- name: CreateUser :one
insert into users (id, name, email)
values ($1, $2, $3)
returning *;

-- name: CreateUserWithPassword :one
insert into users (name, email, hashed_password)
values ($1, $2, $3)
returning *;

-- name: GetUserByID :one
select * from users
where id = $1;

-- name: GetUserByEmail :one
select * from users
where email = $1;

-- name: ListUsers :many
select * from users
order by created_at desc;

-- name: UpdateUser :one
update users
set name  = $2,
    email = $3
where id = $1
returning *;

-- name: MarkEmailVerified :exec
update users
set email_verified = true
where id = $1;

-- name: SearchUsersByEmail :many
select id, name, email from users
where email ilike $1 || '%'
  and email_verified = true
  and id != $2
order by email
limit 10;

-- name: DeleteUser :exec
delete from users
where id = $1;