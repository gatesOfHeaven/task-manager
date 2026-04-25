-- name: PullRequestEventContext :one
select
    sqlc.embed(pr),
    sqlc.embed(r),
    sqlc.embed(p),
    sqlc.embed(t)
from pull_requests pr
join repositories r
  on r.id = pr.repository
join projects p
  on p.id = r.project
join tasks t
  on t.id = pr.task and t.project = p.id
where pr.id = $1;

-- name: GetPullRequestByRepositoryAndNumber :one
select *
from pull_requests
where repository = $1
  and external_pr_number = $2
  and deleted_at is null;

-- name: GetPullRequestsByRepositoryAndNumbers :many
select *
from pull_requests
where repository = $1
  and external_pr_number = any($2::int[])
  and deleted_at is null;
  
-- name: UpdatePullRequestState :exec
update pull_requests
set state      = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null;

-- name: UpdatePullRequestMeta :exec
update pull_requests
set external_pr_number = $2,
    name               = $3,
    state              = $4,
    updated_at         = now()
where id         = $1
  and deleted_at is null;