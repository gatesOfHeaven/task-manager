-- name: CreatePullRequest :one
insert into pull_requests (repository, external_pr_number, author, name, state)
values ($1, $2, $3, $4, $5)
returning *;

-- name: GetPullRequestByID :one
select * from pull_requests
where id         = $1
  and deleted_at is null;

-- name: GetPullRequestByExternalNumber :one
select * from pull_requests
where repository       = $1
  and external_pr_number = $2
  and deleted_at       is null;

-- name: ListPullRequestsByRepository :many
select * from pull_requests
where repository = $1
  and deleted_at is null
order by created_at desc;

-- name: ListPullRequestsByState :many
select * from pull_requests
where repository = $1
  and state      = $2
  and deleted_at is null
order by created_at desc;

-- name: UpdatePullRequest :one
update pull_requests
set name       = $2,
    state      = $3,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeletePullRequest :one
update pull_requests
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
