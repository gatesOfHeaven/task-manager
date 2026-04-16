-- name: CreateOrganizationRole :one
insert into organization_roles (organization, name, org_permissions, members_permissions, roles_permissions)
values ($1, $2, $3, $4, $5)
returning *;

-- name: GetOrganizationRoleByID :one
select * from organization_roles
where id         = $1
  and deleted_at is null;

-- name: ListOrganizationRoles :many
select * from organization_roles
where organization = $1
  and deleted_at   is null
order by created_at desc;

-- name: UpdateOrganizationRole :one
update organization_roles
set name                = $2,
    org_permissions     = $3,
    members_permissions = $4,
    roles_permissions   = $5,
    updated_at          = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteOrganizationRole :one
update organization_roles
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;

-- name: OrganizationRoleContext :one
select
  sqlc.embed(o),
  sqlc.embed(m_actor),
  sqlc.embed(r_actor),
  sqlc.embed(u_actor),
  r_target.id            as target_role_id,
  r_target.organization  as target_org_id,
  r_target.name          as target_role_name
from organizations o
join organization_members m_actor
  on m_actor.organization = o.id
  and m_actor."user" = $2
join organization_roles r_actor
  on r_actor.id = m_actor.role
join users u_actor
  on u_actor.id = m_actor."user"
join organization_roles r_target
  on r_target.id = $3
  and r_target.organization = o.id
where o.id = $1;