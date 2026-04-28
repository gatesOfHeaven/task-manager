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

-- name: PullRequestContext :one
select
    sqlc.embed(pr),
    sqlc.embed(r),
    sqlc.embed(p),
    sqlc.embed(role)
from pull_requests pr
join repositories r
  on r.id = pr.repository
join projects p
  on p.id = r.project
join project_members m
  on m.project = p.id and m.user = $5 and m.deleted_at is null
join project_roles role
  on role.id = m.role and role.deleted_at is null
where p.organization = $1
  and p.id = $2
  and r.id = $3
  and pr.id = $4
  and p.deleted_at is null
  and r.deleted_at is null
  and pr.deleted_at is null;

-- name: GetPullRequestInfoByID :one
select
  sqlc.embed(pr),
  sqlc.embed(u),
  sqlc.embed(r),
  sqlc.embed(p),

  t.id          as task_id,
  t.sprint      as task_sprint,
  t.task_number as task_number,
  t.title       as task_title,
  t.status      as task_status,
  t.description as task_description,
  t.created_by  as task_created_by,
  t.tag_id      as task_tag_id,
  coalesce(
    json_agg(json_build_object('id', au.id, 'name', au.name) order by ta.created_at asc)
    filter (where ta.user_id is not null),
    '[]'::json
  ) as task_assignees,

  s.id        as sprint_id,
  s.name      as sprint_name

from pull_requests pr
join users u on u.id = pr.author
join repositories r on r.id = pr.repository
join projects p on p.id = r.project
left join tasks t on t.id = pr.task
left join sprints s on s.id = t.sprint
left join task_assignees ta on ta.task_id = t.id
left join users au on au.id = ta.user_id
where pr.id = $1
  and pr.deleted_at is null
group by pr.id, pr.repository, pr.external_pr_number, pr.author, pr.task,
         pr.name, pr.description, pr.state, pr.source_branch, pr.target_branch,
         pr.created_at, pr.updated_at, pr.deleted_at,
         u.id, u.name, u.email, u.hashed_password, u.email_verified, u.created_at,
         r.id, r.project, r.githost_type, r.githost_url, r.internal_id, r.name,
         r.secret_key, r.secret_expires_at, r.default_branch,
         r.created_at, r.updated_at, r.deleted_at,
         p.id, p.organization, p.owner, p.name, p.description, p.code, p.task_counter,
         p.created_at, p.updated_at, p.deleted_at,
         t.id, t.sprint, t.task_number, t.title, t.status, t.description,
         t.created_by, t.tag_id,
         s.id, s.name;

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

-- name: UpdatePullRequestEditableFields :execrows
update pull_requests
set name        = coalesce(nullif(sqlc.arg(name), ''), name),
    description = coalesce(nullif(sqlc.arg(description), ''), description),
    updated_at  = now()
where id         = $1
  and repository = $2
  and deleted_at is null;