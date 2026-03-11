-- name: AddTagToTask :one
insert into task_tags (task_id, tag_id)
values ($1, $2)
returning *;

-- name: RemoveTagFromTask :exec
delete from task_tags
where task_id = $1
  and tag_id  = $2;

-- name: RemoveAllTagsFromTask :exec
delete from task_tags
where task_id = $1;

-- name: ListTagsByTask :many
select t.*
from task_tags tt
join tags t on t.id = tt.tag_id
where tt.task_id   = $1
  and t.deleted_at is null
order by t.name asc;

-- name: ListTasksByTag :many
select t.*
from task_tags tt
join tasks t on t.id = tt.task_id
where tt.tag_id    = $1
  and t.deleted_at is null
order by t.created_at desc;
