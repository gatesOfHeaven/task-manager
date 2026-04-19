-- name: CreateSprint :one
insert into sprints (project, name, description, start_date, end_date)
values ($1, $2, $3, $4, $5)
returning *;

-- name: GetSprintByID :one
select * from sprints
where id         = $1
  and deleted_at is null;

-- name: ListSprintsByProject :many
select * from sprints
where project    = $1
  and deleted_at is null
order by start_date asc;

-- name: ListActiveSprintsByProject :many
select * from sprints
where project    = $1
  and start_date <= now()
  and end_date   >= now()
  and deleted_at is null
order by start_date asc;

-- name: UpdateSprint :one
update sprints
set name        = $2,
    description = $3,
    start_date  = $4,
    end_date    = $5,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteSprint :one
update sprints
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;

-- name: CheckSprintOverlap :one
select count(*) from sprints
where project    = $1
  and id        != $2
  and start_date < $4
  and end_date   > $3
  and deleted_at is null;
