-- name: CreateTask :one
insert into tasks (sprint, parent, created_by, title, status, description, tag_id, start_date, end_date, task_number)
values ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
returning *;

-- name: CreatePersonalTask :one
insert into tasks (parent, created_by, title, status, description, tag_id, start_date, end_date)
values ($1, $2, $3, $4, $5, $6, $7, $8)
returning *;

-- name: GetTaskByID :one
select * from tasks
where id         = $1
  and deleted_at is null;

-- name: ListRootTasksBySprint :many
select t.*,
  coalesce(
    json_agg(json_build_object('id', u.id, 'name', u.name) order by ta.created_at asc)
    filter (where ta.user_id is not null),
    '[]'::json
  ) as assignees
from tasks t
left join task_assignees ta on ta.task_id = t.id
left join users u on u.id = ta.user_id
where t.sprint     = $1
  and t.parent     is null
  and t.deleted_at is null
group by t.id
order by t.created_at desc;

-- name: ListTasksBySprint :many
select t.*,
  coalesce(
    json_agg(json_build_object('id', u.id, 'name', u.name) order by ta.created_at asc)
    filter (where ta.user_id is not null),
    '[]'::json
  ) as assignees
from tasks t
left join task_assignees ta on ta.task_id = t.id
left join users u on u.id = ta.user_id
where t.sprint     = $1
  and t.deleted_at is null
group by t.id
order by t.created_at desc;

-- name: ListSubtasks :many
select * from tasks
where parent     = $1
  and deleted_at is null
order by created_at asc;

-- name: ListTasksByCreator :many
select * from tasks
where created_by = $1
  and deleted_at is null
order by created_at desc;

-- name: ListTasksByStatus :many
select * from tasks
where status     = $1
  and deleted_at is null
order by created_at desc;

-- name: ListMyTasks :many
select t.*,
  coalesce(
    json_agg(json_build_object('id', u.id, 'name', u.name) order by ta2.created_at asc)
    filter (where ta2.user_id is not null),
    '[]'::json
  ) as assignees
from tasks t
left join task_assignees ta on ta.task_id = t.id
left join task_assignees ta2 on ta2.task_id = t.id
left join users u on u.id = ta2.user_id
where (t.created_by = $1 or ta.user_id = $1)
  and t.sprint      is null
  and t.deleted_at  is null
group by t.id
order by t.created_at desc;

-- name: UpdateTask :one
update tasks
set title       = $2,
    description = $3,
    status      = $4,
    sprint      = $5,
    tag_id      = $6,
    start_date  = $7,
    end_date    = $8,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: UpdatePersonalTask :one
update tasks
set title       = $2,
    description = $3,
    status      = $4,
    tag_id      = $5,
    start_date  = $6,
    end_date    = $7,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteTask :one
update tasks
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;

-- name: TaskContext :one
SELECT
  sqlc.embed(t),
  sqlc.embed(s),
  sqlc.embed(p),
  sqlc.embed(m),
  sqlc.embed(r),
  sqlc.embed(o),
  sqlc.embed(u)
FROM tasks t
JOIN sprints s
  ON s.id = t.sprint
JOIN projects p
  ON p.id = s.project
JOIN project_members m
  ON m.project = p.id
JOIN project_roles r
  ON r.id = m.role
JOIN organizations o
  ON o.id = p.organization
JOIN users u
  ON u.id = m.user
WHERE t.id           = $1
  AND t.sprint       = $2
  AND s.project      = $3
  AND p.organization = $4
  AND m.user         = $5
  AND t.deleted_at IS NULL
  AND s.deleted_at IS NULL
  AND p.deleted_at IS NULL
  AND m.deleted_at IS NULL;

-- name: SprintTaskContext :one
SELECT
  sqlc.embed(s),
  sqlc.embed(p),
  sqlc.embed(m),
  sqlc.embed(r),
  sqlc.embed(o),
  sqlc.embed(u)
FROM sprints s
JOIN projects p
  ON p.id = s.project
JOIN project_members m
  ON m.project = p.id
JOIN project_roles r
  ON r.id = m.role
JOIN organizations o
  ON o.id = p.organization
JOIN users u
  ON u.id = m.user
WHERE s.id           = $1
  AND s.project      = $2
  AND p.organization = $3
  AND m.user         = $4
  AND s.deleted_at IS NULL
  AND p.deleted_at IS NULL
  AND m.deleted_at IS NULL;

-- name: GetTaskWithAuthor :one
SELECT
  sqlc.embed(t),
  sqlc.embed(u)
FROM tasks t
JOIN users u ON u.id = t.created_by
WHERE t.id         = $1
  AND t.deleted_at IS NULL;

-- name: GetTaskByPR :one
select task
from pull_requests
where id = $1;