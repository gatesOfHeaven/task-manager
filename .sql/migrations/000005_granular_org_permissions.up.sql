-- Create new permission enum types
CREATE TYPE org_members_permission AS ENUM (
    'members:invite',
    'members:update',
    'members:delete'
);

CREATE TYPE org_roles_permission AS ENUM (
    'roles:create',
    'roles:update',
    'roles:delete'
);

-- Extend existing org_permission enum with the new value
ALTER TYPE org_permission ADD VALUE IF NOT EXISTS 'org:statistics';

-- Split the single permissions column into three typed columns
ALTER TABLE organization_roles
    RENAME COLUMN permissions TO org_permissions;

ALTER TABLE organization_roles
    ADD COLUMN members_permissions org_members_permission[] NOT NULL DEFAULT '{}',
    ADD COLUMN roles_permissions   org_roles_permission[]   NOT NULL DEFAULT '{}';

-- Backfill: promote roles that already hold all org permissions to also hold all member and role permissions.
UPDATE organization_roles
SET members_permissions = ARRAY['members:invite', 'members:update', 'members:delete']::org_members_permission[],
    roles_permissions   = ARRAY['roles:create', 'roles:update', 'roles:delete']::org_roles_permission[]
WHERE org_permissions @> ARRAY['org:read', 'org:update', 'org:delete']::org_permission[];
