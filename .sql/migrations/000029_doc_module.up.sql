do $$
begin
    create type doc_editor_type as enum ('user', 'ai');
exception
    when duplicate_object then null;
end $$;

alter type project_permission add value if not exists 'doc:read';
alter type project_permission add value if not exists 'doc:write';

create table if not exists doc_directories (
    id         uuid        primary key default gen_random_uuid(),
    project    uuid        not null references projects(id) on delete cascade,
    parent     uuid        references doc_directories(id) on delete cascade,
    name       text        not null,
    created_by uuid        not null references users(id) on delete restrict,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create unique index if not exists doc_directories_root_per_project
    on doc_directories (project)
    where parent is null and deleted_at is null;

create table if not exists doc_files (
    id         uuid        primary key default gen_random_uuid(),
    directory  uuid        not null references doc_directories(id) on delete cascade,
    name       text        not null,
    content    text        not null default '',
    created_by uuid        not null references users(id) on delete restrict,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create table if not exists doc_file_snapshots (
    id          uuid            primary key default gen_random_uuid(),
    file        uuid            not null references doc_files(id) on delete cascade,
    content     text            not null,
    editor_id   uuid            not null,
    editor_type doc_editor_type not null,
    created_at  timestamptz     not null default now()
);
