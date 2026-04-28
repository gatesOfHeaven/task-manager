alter table project_roles
add column pr_permissions pr_permission[] not null default '{}'::pr_permission[];

alter table project_roles
alter column permissions             set default '{project:read}'::project_permission[],
alter column task_permissions        set default '{task:read}'::task_permission[],
alter column repository_permissions  set default '{repository:read}'::repository_permission[];

alter table projects
drop column pr_permissions;
