-- project_roles: remove task_permissions column
alter table project_roles
    drop column if exists task_permissions,
    alter column permissions drop default;

-- task_permission: drop type
drop type if exists task_permission;

-- Note: PostgreSQL does not support removing enum values.
-- To roll back the added enum values, recreate the types from scratch
-- (requires migrating dependent columns first).
