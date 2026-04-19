-- name: SeedOrgSystemPreferences :exec
insert into status_preferences (status_id, org_id, position)
select
    s.id,
    $1,
    (row_number() over (order by s.created_at asc) - 1)::int
from statuses s
where s.is_default = true
  and s.deleted_at is null
on conflict do nothing;

-- name: SeedUserSystemPreferences :exec
insert into status_preferences (status_id, user_id, position)
select
    s.id,
    $1,
    ((select coalesce(max(position), -1) + 1 from status_preferences where user_id = $1) +
    (row_number() over (order by s.created_at asc) - 1))::int
from statuses s
where s.is_default = true
  and s.deleted_at is null
on conflict do nothing;

-- name: InsertStatusPreference :one
insert into status_preferences (status_id, org_id, user_id, position)
values ($1, $2, $3, $4)
returning *;

-- name: UpsertOrgStatusPreferences :exec
insert into status_preferences (status_id, org_id, position)
select unnest($1::uuid[]), $2::uuid, generate_series(0, array_length($1::uuid[], 1) - 1)
on conflict (status_id, org_id) where org_id is not null
do update set position = excluded.position;

-- name: UpsertUserStatusPreferences :exec
insert into status_preferences (status_id, user_id, position)
select unnest($1::uuid[]), $2::uuid, generate_series(0, array_length($1::uuid[], 1) - 1)
on conflict (status_id, user_id) where user_id is not null
do update set position = excluded.position;

-- name: DeleteOrgStatusPreference :one
delete from status_preferences
where status_id = $1
  and org_id = $2
returning *;

-- name: DeleteUserStatusPreference :one
delete from status_preferences
where status_id = $1
  and user_id = $2
returning *;

-- name: DeleteOrgStatusPreferencesByIDs :exec
delete from status_preferences
where org_id = $1
  and status_id = any($2::uuid[]);

-- name: DeleteUserStatusPreferencesByIDs :exec
delete from status_preferences
where user_id = $1
  and status_id = any($2::uuid[]);

-- name: GetMaxOrgPreferencePosition :one
select coalesce(max(position), -1)::int as max_position
from status_preferences
where org_id = $1;

-- name: GetMaxUserPreferencePosition :one
select coalesce(max(position), -1)::int as max_position
from status_preferences
where user_id = $1;
