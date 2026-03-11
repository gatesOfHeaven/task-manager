-- name: CreatePRReview :one
insert into pr_reviews (pr, author, author_type, state, summary)
values ($1, $2, $3, $4, $5)
returning *;

-- name: GetPRReviewByID :one
select * from pr_reviews
where id         = $1
  and deleted_at is null;

-- name: ListPRReviewsByPR :many
select * from pr_reviews
where pr         = $1
  and deleted_at is null
order by created_at desc;

-- name: ListPRReviewsByAuthor :many
select * from pr_reviews
where author     = $1
  and deleted_at is null
order by created_at desc;

-- name: ListPRReviewsByAuthorType :many
select * from pr_reviews
where pr          = $1
  and author_type = $2
  and deleted_at  is null
order by created_at desc;

-- name: UpdatePRReview :one
update pr_reviews
set state      = $2,
    summary    = $3,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeletePRReview :one
update pr_reviews
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
