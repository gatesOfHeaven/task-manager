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
