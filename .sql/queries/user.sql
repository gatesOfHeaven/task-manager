-- name: CreateUser :one
    insert into users (name, email, password)
    values ($1, $2, $3)
    returning *;

-- name: GetUserByID :one
    select * from users where id = $1;

-- name: GetUserByEmail :one
    select * from users where email = $1 and password is not null;

-- name: UpdateUserPassword :one
    update users
    set password = $2, updated_at = now()
    where id = $1
    returning *;

-- name: UpdateUser :one
    update users
    set name = $2, email = $3, updated_at = now()
    where id = $1
    returning *;