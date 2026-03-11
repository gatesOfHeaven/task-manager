-- name: CreatePRComment :one
insert into pr_comments (pr_review, file_path, line, comment)
values ($1, $2, $3, $4)
returning *;

-- name: GetPRCommentByID :one
select * from pr_comments
where id         = $1
  and deleted_at is null;

-- name: ListPRCommentsByReview :many
select * from pr_comments
where pr_review  = $1
  and deleted_at is null
order by file_path asc, line asc;

-- name: ListPRCommentsByFile :many
select * from pr_comments
where pr_review  = $1
  and file_path  = $2
  and deleted_at is null
order by line asc;

-- name: UpdatePRComment :one
update pr_comments
set comment    = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeletePRComment :one
update pr_comments
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
