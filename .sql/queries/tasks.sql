-- name: CreateTask :one
insert into tasks (sprint, parent, created_by, title, status, description, pr)
values ($1, $2, $3, $4, $5, $6, $7)
returning *;

-- name: GetTaskByID :one
select * from tasks
where id         = $1
  and deleted_at is null;

-- name: ListTasksBySprint :many
select * from tasks
where sprint     = $1
  and deleted_at is null
order by created_at desc;

-- name: ListTasksByStatus :many
select * from tasks
where status     = $1
  and deleted_at is null
order by created_at desc;

-- name: ListTasksByCreator :many
select * from tasks
where created_by = $1
  and deleted_at is null
order by created_at desc;

-- name: ListSubtasks :many
select * from tasks
where parent     = $1
  and deleted_at is null
order by created_at asc;

-- name: ListRootTasksBySprint :many
select * from tasks
where sprint     = $1
  and parent     is null
  and deleted_at is null
order by created_at desc;

-- name: UpdateTask :one
update tasks
set title       = $2,
    description = $3,
    status      = $4,
    sprint      = $5,
    pr          = $6,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: UpdateTaskStatus :one
update tasks
set status     = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteTask :one
update tasks
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;

-- name: ListMyTasks :many
select distinct t.id, t.sprint, t.parent, t.created_by, t.title, t.status, t.description, t.pr, t.created_at, t.updated_at, t.deleted_at
from tasks t
left join task_assignees ta on ta.task_id = t.id
where (t.created_by = $1 or ta.user_id = $1)
  and t.deleted_at is null
order by t.created_at desc;
