alter table projects
add column pr_permissions pr_permission[] not null default '{pr:edit}'::pr_permission[];

alter table project_roles
alter column permissions             drop default,
alter column task_permissions        drop default,
alter column repository_permissions  drop default;

alter table project_roles
drop column pr_permissions;
