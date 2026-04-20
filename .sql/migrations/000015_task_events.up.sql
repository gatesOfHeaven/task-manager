do $$
begin
    create type task_event_type as enum (
        'comment',
        'update',
        'git:push',
        'pr:opened',
        'pr:closed',
        'pr:review'
    );
exception
    when duplicate_object then null;
end $$;

do $$
begin
    create type task_event_comment_change_field as enum (
        'sprint',
        'title',
        'description',
        'status',
        'assignee',
        'parent',
        'tag',
        'start_date',
        'end_date'
    );
exception
    when duplicate_object then null;
end $$;

create table if not exists task_events (
    id         uuid            primary key default gen_random_uuid(),
    task       uuid            not null references tasks(id) on delete cascade,
    type       task_event_type not null,
    created_at timestamptz     not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

create table if not exists task_event_comments (
    id         uuid        primary key default gen_random_uuid(),
    event      uuid        not null references task_events(id) on delete cascade,
    "user"    uuid        not null references users(id) on delete restrict,
    content    text,
    created_at timestamptz not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

create table if not exists task_event_comment_changes (
    id         uuid                            primary key default gen_random_uuid(),
    comment    uuid                            not null references task_event_comments(id) on delete cascade,
    field      task_event_comment_change_field not null,
    old_value  text,
    new_value  text,
    created_at timestamptz                     not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

create table if not exists task_event_git_pushes (
    id                  uuid          primary key default gen_random_uuid(),
    event               uuid          not null references task_events(id) on delete cascade,
    repository          uuid          references repositories(id) on delete cascade,
    last_commit         character(40) not null,
    last_commit_message text          not null,
    total_commits_count int,
    git_user_id         int           not null,
    git_user_name       text,
    git_user_username   text          not null,
    git_user_email      text,
    git_user_avatar_url text,
    created_at          timestamptz   not null default now(),
    updated_at          timestamptz,
    deleted_at          timestamptz
);

do $$
begin
    if not exists (
        select 1
        from pg_constraint
        where conname = 'task_event_git_pushes_repository_fkey'
    ) then
        alter table task_event_git_pushes
            add constraint task_event_git_pushes_repository_fkey
            foreign key (repository) references repositories(id) on delete cascade;
    end if;
end $$;

create table if not exists task_event_prs (
    id         uuid        primary key default gen_random_uuid(),
    event      uuid        not null references task_events(id) on delete cascade,
    pr         uuid        not null references pull_requests(id) on delete cascade,
    created_at timestamptz not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

create table if not exists pr_reviews (
    id          uuid                  primary key default gen_random_uuid(),
    event       uuid                  not null references task_events(id) on delete cascade,
    author      uuid                  references users(id) on delete set null,
    author_type pr_review_author_type not null,
    state       pr_review_state       not null,
    summary     text,
    created_at  timestamptz           not null default now(),
    updated_at  timestamptz,
    deleted_at  timestamptz,

    constraint chk_author_nullable check (
        (author_type = 'ai' and author is null) or
        (author_type = 'human' and author is not null)
    )
);

create table if not exists pr_comments (
    id         uuid        primary key default gen_random_uuid(),
    pr_review  uuid        not null references pr_reviews(id) on delete cascade,
    file_path  text        not null,
    line       int         not null,
    comment    text        not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

alter table if exists tasks
    drop column if exists pr;

alter table if exists pull_requests
    add column if not exists task uuid;

do $$
begin
    if exists (
        select 1
        from information_schema.columns
        where table_schema = 'public'
          and table_name = 'pull_requests'
          and column_name = 'author'
          and data_type <> 'uuid'
    ) then
        alter table pull_requests
            alter column author type uuid using nullif(author, '')::uuid;
    end if;
end $$;

do $$
begin
    if not exists (
        select 1
        from pg_constraint
        where conname = 'pull_requests_author_fkey'
    ) then
        alter table pull_requests
            add constraint pull_requests_author_fkey foreign key (author) references users(id) on delete restrict;
    end if;
end $$;

do $$
begin
    if not exists (
        select 1
        from pg_constraint
        where conname = 'pull_requests_task_fkey'
    ) then
        alter table pull_requests
            add constraint pull_requests_task_fkey foreign key (task) references tasks(id) on delete cascade;
    end if;
end $$;

do $$
begin
    if exists (
        select 1
        from information_schema.columns
        where table_schema = 'public'
          and table_name = 'pr_reviews'
          and column_name = 'pr'
    ) then
        alter table pr_reviews drop column pr;
    end if;
end $$;

alter table if exists pr_reviews
    add column if not exists event uuid;

do $$
begin
    if not exists (
        select 1
        from pg_constraint
        where conname = 'pr_reviews_event_fkey'
    ) then
        alter table pr_reviews
            add constraint pr_reviews_event_fkey foreign key (event) references task_events(id) on delete cascade;
    end if;
end $$;
