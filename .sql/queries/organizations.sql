-- name: CreateOrganization :one
insert into organizations (owner, name, description)
values ($1, $2, $3)
returning *;

-- name: GetOrganizationByID :one
select * from organizations
where id         = $1
  and deleted_at is null;

-- name: ListOrganizationsByMember :many
select o.* from organizations o
join organization_members om on om.organization = o.id
where om."user"    = $1
  and om.deleted_at is null
  and o.deleted_at  is null
order by o.created_at desc;

-- name: ListOrganizationsByMemberWithRole :many
select o.*, r.name as role_name
from organizations o
join organization_members om on om.organization = o.id
join organization_roles r on r.id = om.role
where om."user"    = $1
  and om.deleted_at is null
  and o.deleted_at  is null
  and r.deleted_at  is null
order by o.created_at desc;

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

-- name: OrganizationContext :one
SELECT
  sqlc.embed(o),
  sqlc.embed(m),
  sqlc.embed(r),
  sqlc.embed(u)
FROM organizations o
JOIN organization_members m
  ON m.organization = o.id
JOIN organization_roles r
  ON r.id = m.role
JOIN users u
  ON u.id = m.user
WHERE o.id = $1
  AND m.user = $2;