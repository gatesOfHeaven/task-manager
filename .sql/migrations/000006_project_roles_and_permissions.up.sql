-- org_permission: new values
alter type org_permission add value if not exists 'org:manage_integrations';

-- org_members_permission: new values
alter type org_members_permission add value if not exists 'members:read';
alter type org_members_permission add value if not exists 'members:manage_status';

-- org_roles_permission: new values
alter type org_roles_permission add value if not exists 'roles:read';
alter type org_roles_permission add value if not exists 'roles:assign';

-- project_permission: new values
alter type project_permission add value if not exists 'project:manage_members';
alter type project_permission add value if not exists 'project:manage_roles';
alter type project_permission add value if not exists 'project:manage_sprints';
alter type project_permission add value if not exists 'project:manage_repositories';
alter type project_permission add value if not exists 'project:manage_plugins';

-- task_permission: new type
create type task_permission as enum (
    'task:create',
    'task:read',
    'task:update',
    'task:delete',
    'task:assign',
    'task:manage_tags'
);

-- project_roles: add task_permissions column and default for permissions
alter table project_roles
    alter column permissions set default '{}',
    add column if not exists task_permissions task_permission[] not null default '{}';
