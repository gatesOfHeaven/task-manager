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

-- name: GetTaskByProjectCodeAndNumber :one
select t.id
from tasks t
join sprints s on s.id = t.sprint
join projects p on p.id = s.project
where p.code       = $1
  and t.task_number = $2
  and t.deleted_at  is null
  and s.deleted_at  is null
  and p.deleted_at  is null;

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
    git_user_avatar_url,
    branch
)
select inserted_event.id, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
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
        state,
        source_branch,
        target_branch
    )
    select $2, $3, $4, inserted_event.task, $5, $6, $7, $8
    from inserted_event
    returning *
)
insert into task_event_prs (event, pr)
select inserted_event.id, inserted_pull_request.id
from inserted_event
join inserted_pull_request on true;

-- name: CreatePullRequestReturning :one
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
        state,
        source_branch,
        target_branch
    )
    select $2, $3, $4, inserted_event.task, $5, $6, $7, $8
    from inserted_event
    returning *
)
insert into task_event_prs (event, pr)
select inserted_event.id, inserted_pull_request.id
from inserted_event
join inserted_pull_request on true
returning (select id from inserted_pull_request);

-- name: CreatePRFinishEvent :exec
with inserted_event as (
    insert into task_events (task, type)
    values ($1, 'pr:finish')
    returning *
)
insert into pr_finishes (event, pr, initiator, state)
select inserted_event.id, $2, $3, $4
from inserted_event;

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

-- name: ListTaskPullRequests :many
select
    pr.id,
    pr.repository,
    pr.external_pr_number,
    pr.name,
    pr.state,
    pr.source_branch,
    pr.target_branch,
    pr.created_at,
    r.githost_url,
    r.internal_id as repository_internal_id
from pull_requests pr
join repositories r
    on r.id = pr.repository
   and r.deleted_at is null
where pr.task       = $1
  and pr.deleted_at is null
order by pr.created_at desc;

-- name: GetTaskEventByID :one
select *
from task_events
where id = $1;

-- name: GetTaskEventsByTask :many
select
    jsonb_build_object(
        'event', to_jsonb(te),
        'created_at', te.created_at,
        'comment', to_jsonb(tec),
        'comment_changes', coalesce(cc.comment_changes, '[]'::jsonb),
        'git_push', to_jsonb(tegp),
        'pull_request_link', to_jsonb(tepr),
        'pull_request', to_jsonb(pr_table),
        'repository', to_jsonb(r),
        'pr_review', to_jsonb(prr),
        'pr_finish', to_jsonb(prf),
        'comment_user', to_jsonb(u_comment),
        'pr_author', to_jsonb(u_pr_author),
        'review_author', to_jsonb(u_review_author),
        'finish_initiator', to_jsonb(u_finish_initiator)
    ) as event_payload
from task_events te

-- comment
left join task_event_comments tec
    on tec.event = te.id
   and tec.deleted_at is null

left join users u_comment
    on u_comment.id = tec."user"

-- git push
left join task_event_git_pushes tegp
    on tegp.event = te.id
   and tegp.deleted_at is null

left join repositories r
    on r.id = tegp.repository
   and r.deleted_at is null

-- PR link
left join task_event_prs tepr
    on tepr.event = te.id
   and tepr.deleted_at is null

left join pull_requests pr_table
    on pr_table.id = tepr.pr
   and pr_table.deleted_at is null

left join users u_pr_author
    on u_pr_author.id = pr_table.author

-- PR review
left join pr_reviews prr
    on prr.event = te.id
   and prr.deleted_at is null

left join users u_review_author
    on u_review_author.id = prr.author

-- PR finish
left join pr_finishes prf
    on prf.event = te.id

left join users u_finish_initiator
    on u_finish_initiator.id = prf.initiator

-- comment changes (1-to-many, safely aggregated)
left join lateral (
    select
        jsonb_agg(
            jsonb_build_object(
                'id', tecc.id,
                'field', tecc.field,
                'old_value', tecc.old_value,
                'new_value', tecc.new_value,
                'created_at', tecc.created_at
            )
        ) as comment_changes
    from task_event_comment_changes tecc
    where tecc.comment = tec.id
      and tecc.deleted_at is null
) cc on true

where te.task = $1
  and te.deleted_at is null

order by te.created_at desc;