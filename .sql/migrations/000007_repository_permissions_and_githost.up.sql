do $$
begin
    if not exists (select 1 from pg_type where typname = 'githost_type') then
        create type githost_type as enum ('gitlab', 'github');
    end if;
end $$;

do $$
begin
    if not exists (select 1 from pg_type where typname = 'repository_permission') then
        create type repository_permission as enum (
            'repository:read',
            'repository:update',
            'repository:delete',
            'repository:rotate_secret'
        );
    end if;
end $$;

alter type project_permission add value if not exists 'project:read_repositories';

alter table project_roles
    add column if not exists repository_permissions repository_permission[] not null default '{}';

alter table repositories
    drop column if exists owner,
    drop column if exists external_id,
    drop column if exists name,
    add column if not exists githost_type githost_type not null default 'gitlab',
    add column if not exists githost_url text not null default '',
    add column if not exists internal_id int not null default 0,
    add column if not exists name text not null default '',
    drop column if exists permissions,
    add column if not exists secret_key text not null default '',
    add column if not exists secret_expires_at timestamptz not null default now(),
    add column if not exists updated_at timestamptz;

delete from repositories
where project is null;

alter table repositories
    alter column project set not null,
    alter column githost_type drop default,
    alter column githost_url drop default,
    alter column internal_id drop default,
    alter column name drop default,
    alter column secret_key drop default,
    alter column secret_expires_at drop default;

do $$
begin
    if not exists (
        select 1
        from pg_constraint
        where conname = 'repositories_project_githost_type_internal_id_key'
    ) then
        alter table repositories
            add constraint repositories_project_githost_type_internal_id_key
            unique (project, githost_type, internal_id);
    end if;
end $$;

do $$
begin
    if not exists (
        select 1
        from pg_constraint
        where conname = 'repositories_project_githost_type_name_key'
    ) then
        alter table repositories
            add constraint repositories_project_githost_type_name_key
            unique (project, githost_type, name);
    end if;
end $$;
