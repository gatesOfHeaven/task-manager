-- name: CreateOrganizationMember :one
insert into organization_members (organization, "user", role, status)
values ($1, $2, $3, $4)
returning *;

-- name: GetOrganizationMemberByID :one
select * from organization_members
where id         = $1
  and deleted_at is null;

-- name: GetOrganizationMember :one
select * from organization_members
where organization = $1
  and "user"       = $2
  and deleted_at   is null;

-- name: ListOrganizationMembers :many
select * from organization_members
where organization = $1
  and deleted_at   is null
order by created_at desc;

-- name: ListOrganizationMembersByStatus :many
select * from organization_members
where organization = $1
  and status       = $2
  and deleted_at   is null
order by created_at desc;

-- name: UpdateOrganizationMemberRole :one
update organization_members
set role       = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: UpdateOrganizationMemberStatus :one
update organization_members
set status     = $2,
    updated_at = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteOrganizationMember :one
update organization_members
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
