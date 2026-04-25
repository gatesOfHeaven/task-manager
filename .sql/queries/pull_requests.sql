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
left join sprints s
  on s.project = p.id
left join tasks t
  on t.id = pr.task and t.sprint = s.id
where pr.id = $1;

-- name: GetPullRequestInfoByID :one
select
  sqlc.embed(pr),
  sqlc.embed(u),
  sqlc.embed(r),

  t.id        as task_id,
  t.title     as task_title,
  t.sprint    as task_sprint,

  s.id        as sprint_id,
  s.name      as sprint_name

from pull_requests pr
join users u on u.id = pr.author
join repositories r on r.id = pr.repository
left join tasks t on t.id = pr.task
left join sprints s on s.id = t.sprint
where pr.id = $1
  and pr.deleted_at is null;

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

-- name: CreatePullRequestWithoutTask :exec
insert into pull_requests (repository, external_pr_number, author, name, state, source_branch, target_branch)
values ($1, $2, $3, $4, $5, $6, $7)
on conflict (repository, external_pr_number) do nothing;

-- name: GetOpenPullRequestByRepositoryAndBranch :one
select *
from pull_requests
where repository    = $1
  and source_branch = $2
  and state         = 'opened'
  and deleted_at is null
limit 1;

-- name: UpdatePullRequestMeta :exec
update pull_requests
set external_pr_number = $2,
    name               = $3,
    state              = $4,
    updated_at         = now()
where id         = $1
  and deleted_at is null;