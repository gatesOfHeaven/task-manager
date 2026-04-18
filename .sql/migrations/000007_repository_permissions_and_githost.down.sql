alter table repositories
    drop constraint if exists repositories_project_githost_type_name_key,
    drop constraint if exists repositories_project_githost_type_internal_id_key,
    drop column if exists githost_type,
    drop column if exists githost_url,
    drop column if exists internal_id,
    drop column if exists secret_key,
    drop column if exists secret_expires_at,
    drop column if exists updated_at,
    add column if not exists owner uuid references users(id) on delete restrict,
    alter column project drop not null,
    alter column project drop default,
    add column if not exists external_id uuid,
    add column if not exists name text;

alter table project_roles
    drop column if exists repository_permissions;

drop type if exists repository_permission;
drop type if exists githost_type;
