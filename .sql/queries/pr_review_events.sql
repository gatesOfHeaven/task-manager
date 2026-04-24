-- name: GetPullRequestTaskID :one
select task
from pull_requests
where id = $1;

-- name: CreateTaskEvent :one
insert into task_events (
    task,
    type
)
values (
    $1,
    $2
)
returning id;

-- name: AttachEventToPRReview :exec
update pr_reviews
set event = $2,
    updated_at = now()
where id = $1
  and event is null;

-- name: GetPRReviewEventID :one
select event
from pr_reviews
where id = $1;