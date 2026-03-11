-- name: CreateOrganization :one
insert into organizations (owner, name, description)
values ($1, $2, $3)
returning *;

-- name: GetOrganizationByID :one
select * from organizations
where id         = $1
  and deleted_at is null;

-- name: ListOrganizationsByOwner :many
select * from organizations
where owner      = $1
  and deleted_at is null
order by created_at desc;

-- name: ListOrganizations :many
select * from organizations
where deleted_at is null
order by created_at desc;

-- name: UpdateOrganization :one
update organizations
set name        = $2,
    description = $3,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteOrganization :one
update organizations
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
