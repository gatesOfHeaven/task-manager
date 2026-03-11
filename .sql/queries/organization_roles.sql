-- name: CreateOrganizationRole :one
insert into organization_roles (organization, name, permissions)
values ($1, $2, $3)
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
set name        = $2,
    permissions = $3,
    updated_at  = now()
where id         = $1
  and deleted_at is null
returning *;

-- name: DeleteOrganizationRole :one
update organization_roles
set deleted_at = now()
where id       = $1
  and deleted_at is null
returning *;
