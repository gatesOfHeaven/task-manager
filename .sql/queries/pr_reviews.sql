-- name: CreatePRReview :one
insert into pr_reviews (
    event,
    pr,
    author,
    author_type,
    state,
    summary
)
values (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
returning id;

-- name: UpdatePRReviewSummary :exec
update pr_reviews
set summary = $2,
    updated_at = now()
where id = $1;

-- name: InsertPRComment :exec
insert into pr_comments (
    pr_review,
    file_path,
    line,
    comment
)
values ($1, $2, $3, $4);

-- name: MarkPRReviewCommented :exec
update pr_reviews
set state = $2,
    updated_at = now()
where id = $1;

-- name: GetPRReviewByID :one
select *
from pr_reviews
where id = $1;

-- name: GetPRReviewByPR :one
select *
from pr_reviews
where pr = $1
order by created_at desc
    limit 1;

-- name: CountPRCommentsByReview :one
select count(*)::bigint
from pr_comments
where pr_review = $1;

-- name: GetPullRequestReviewTarget :one
select
    r.internal_id as repository_id,
    pr.external_pr_number as merge_request_iid
from pull_requests pr
         join repositories r on r.id = pr.repository
where pr.id = $1
  and pr.deleted_at is null;

-- name: DraftPullRequestReview :one
with existing as (
    select r.id, r.pr, r.author, r.author_type, r.state, r.summary, r.created_at, r.deleted_at
    from pr_reviews r
    where r.pr         = $1
      and r.author     = $2
      and r.deleted_at is not null
    limit 1
), inserted as (
    insert into pr_reviews (pr, author, author_type, state, deleted_at)
    select $1, $2, 'human', 'commented', now()
    where not exists (select 1 from existing)
    returning id, pr, author, author_type, state, summary, created_at, deleted_at
)
select * from existing
union all
select * from inserted;

-- name: DeleteDraftReviewComment :exec
update pr_comments
set deleted_at = now()
where id        = $1
  and pr_review = $2
  and deleted_at is null;

-- name: GetDraftReviewComments :many
select id, file_path, line, comment, created_at
from pr_comments
where pr_review  = $1
  and deleted_at is null
order by created_at;

-- name: CreateDraftReviewComment :one
insert into pr_comments (pr_review, file_path, line, comment)
values ($1, $2, $3, $4)
returning id, pr_review, file_path, line, comment, created_at;

-- name: PublishDraftReview :exec
update pr_reviews
set deleted_at = null,
    state      = $2,
    summary    = $3,
    event      = $4,
    updated_at = now()
where id = $1;

-- name: GetPullRequestReviews :many
select
    jsonb_build_object(
        'review', jsonb_build_object(
            'id',         prr.id,
            'pr',         prr.pr,
            'state',      prr.state,
            'created_at', prr.created_at
        ),
        'author', case when u.id is not null then jsonb_build_object(
            'id',   u.id,
            'name', u.name
        ) else null end,
        'comments', coalesce(
            (
                select jsonb_agg(
                    jsonb_build_object(
                        'id',         prc.id,
                        'file',       prc.file_path,
                        'line',       prc.line,
                        'content',    prc.comment,
                        'created_at', prc.created_at
                    ) order by prc.created_at
                )
                from pr_comments prc
                where prc.pr_review = prr.id
                  and prc.deleted_at is null
            ),
            '[]'::jsonb
        )
    ) as review_payload
from pr_reviews prr
left join users u on u.id = prr.author
where prr.pr        = $1
  and prr.deleted_at is null
order by prr.created_at desc;

