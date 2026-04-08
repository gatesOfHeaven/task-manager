ALTER TABLE organization_roles
    DROP COLUMN IF EXISTS members_permissions,
    DROP COLUMN IF EXISTS roles_permissions;

ALTER TABLE organization_roles
    RENAME COLUMN org_permissions TO permissions;

-- Note: Postgres does not support DROP VALUE on enums.
-- org_members_permission and org_roles_permission types are dropped below.
-- org:statistics added to org_permission cannot be removed without recreating the type.
DROP TYPE IF EXISTS org_members_permission;
DROP TYPE IF EXISTS org_roles_permission;
