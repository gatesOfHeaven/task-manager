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