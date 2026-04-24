-- name: CreateCommentTaskEvent :exec
with inserted_event as (
    insert into task_events (task, type)
    values ($1, 'comment')
    returning *
)
insert into task_event_comments (event, "user", content)
select inserted_event.id, $2, $3
from inserted_event;

-- name: ChangeField :one
insert into task_event_comment_changes (comment, field, old_value, new_value)
values ($1, $2, $3, $4)
returning *;

-- name: CreateGitPushTaskEvent :exec
with inserted_event as (
    insert into task_events (task, type)
    values ($1, 'git:push')
    returning *
)
insert into task_event_git_pushes (
    event,
    repository,
    last_commit,
    last_commit_message,
    total_commits_count,
    git_user_id,
    git_user_name,
    git_user_username,
    git_user_email,
    git_user_avatar_url
)
select inserted_event.id, $2, $3, $4, $5, $6, $7, $8, $9, $10
from inserted_event;

-- name: CreatePullRequest :exec
with inserted_event as (
    insert into task_events (task, type)
    values ($1, 'pr:opened')
    returning *
), inserted_pull_request as (
    insert into pull_requests (
        repository,
        external_pr_number,
        author,
        task,
        name,
        state
    )
    select $2, $3, $4, inserted_event.task, $5, $6
    from inserted_event
    returning *
)
insert into task_event_prs (event, pr)
select inserted_event.id, inserted_pull_request.id
from inserted_event
join inserted_pull_request on true;

-- name: ReviewPullRequest :exec
with inserted_event as (
    insert into task_events (task, type)
    values ($1, 'pr:review')
    returning *
)
insert into pr_reviews (event, author, author_type, state, summary)
select inserted_event.id, $2, $3, $4, $5
from inserted_event;

-- name: UpdateTaskStatus :exec
with current_task as (
    select t.id, t.status
    from tasks t
    where t.id = $1
      and t.deleted_at is null
), updated_task as (
    update tasks t
    set status = $3,
        updated_at = now()
    from current_task ct
    where t.id = ct.id
    returning ct.status as old_status, t.status as new_status
), inserted_event as (
    insert into task_events (task, type)
    select ct.id, 'update'
    from current_task ct
    returning *
), inserted_comment as (
    insert into task_event_comments (event, "user", content)
    select inserted_event.id, $2, null
    from inserted_event
    returning *
)
insert into task_event_comment_changes (comment, field, old_value, new_value)
select
    inserted_comment.id,
    'status',
    updated_task.old_status::text,
    updated_task.new_status::text
from inserted_comment
join updated_task on true;

-- name: GetTaskEventByID :one
select *
from task_events
where id = $1;