-- name: CreateOrganizationMember :one
insert into organization_members (organization, "user", role, status)
values ($1, $2, $3, $4)
returning *;

-- name: UpsertOrganizationMember :one
insert into organization_members (organization, "user", role, status)
values ($1, $2, $3, $4)
on conflict (organization, "user") do update
  set role       = excluded.role,
      status     = excluded.status,
      deleted_at = null,
      updated_at = now()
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

-- name: ListOrganizationMembersWithUsers :many
select
    sqlc.embed(om),
    sqlc.embed(u)
from organization_members om
join users u on u.id = om."user"
where om.organization = $1
  and om.deleted_at   is null
order by om.created_at desc;

-- name: GetOrganizationMemberWithRole :one
select
    r.name                as role_name,
    r.org_permissions     as org_permissions,
    r.members_permissions as members_permissions,
    r.roles_permissions   as roles_permissions
from organization_members om
join organization_roles r on r.id = om.role
where om.organization = $1
  and om."user"       = $2
  and om.deleted_at   is null
  and r.deleted_at    is null;

-- name: ListOrganizationMembersWithUsersAndRoles :many
select
    sqlc.embed(om),
    sqlc.embed(u),
    r.name as role_name
from organization_members om
join users u on u.id = om."user"
join organization_roles r on r.id = om.role
where om.organization = $1
  and om.deleted_at   is null
  and r.deleted_at    is null
order by om.created_at desc;

-- name: ListOrganizationAdminMembers :many
select om.* from organization_members om
join organization_roles r on r.id = om.role
where om.organization = $1
  and om.deleted_at   is null
  and r.deleted_at    is null
  and r.org_permissions @> array['org:update', 'org:delete']::org_permission[];

-- name: DeleteOrganizationMember :one
update organization_members
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
