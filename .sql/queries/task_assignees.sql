-- name: AssignTask :one
insert into task_assignees (task_id, user_id)
values ($1, $2)
returning *;

-- name: UnassignTask :exec
delete from task_assignees
where task_id = $1
  and user_id = $2;

-- name: UnassignAllFromTask :exec
delete from task_assignees
where task_id = $1;

-- name: ListTaskAssignees :many
select u.*
from task_assignees ta
join users u on u.id = ta.user_id
where ta.task_id = $1
order by ta.created_at asc;

-- name: ListTasksAssignedToUser :many
select t.*
from task_assignees ta
join tasks t on t.id = ta.task_id
where ta.user_id   = $1
  and t.deleted_at is null
order by t.created_at desc;
