-- name: CreateSnapshot :one
insert into doc_file_snapshots (file, content, editor_id, editor_type)
values ($1, $2, $3, $4)
returning *;

-- name: ListSnapshotsByFile :many
select * from doc_file_snapshots
where file = $1
order by created_at desc;

-- name: GetSnapshotByID :one
select * from doc_file_snapshots
where id   = $1
  and file = $2;
