create type pr_permission as enum (
    'pr:edit',
    'pr:finish'
);

alter table projects
add column pr_permissions pr_permission[] not null default '{pr:edit}'::pr_permission[];
