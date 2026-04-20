alter table if exists tasks
    add column if not exists pr uuid references pull_requests(id) on delete set null;

do $$
begin
    if exists (
        select 1
        from pg_constraint
        where conname = 'pr_reviews_event_fkey'
    ) then
        alter table pr_reviews drop constraint pr_reviews_event_fkey;
    end if;
end $$;

do $$
begin
    if exists (
        select 1
        from information_schema.columns
        where table_schema = 'public'
          and table_name = 'pr_reviews'
          and column_name = 'event'
    ) then
        alter table pr_reviews drop column event;
    end if;
end $$;

alter table if exists pr_reviews
    add column if not exists pr uuid;

do $$
begin
    if exists (
        select 1
        from pg_constraint
        where conname = 'pull_requests_task_fkey'
    ) then
        alter table pull_requests drop constraint pull_requests_task_fkey;
    end if;
end $$;

do $$
begin
    if exists (
        select 1
        from pg_constraint
        where conname = 'pull_requests_author_fkey'
    ) then
        alter table pull_requests drop constraint pull_requests_author_fkey;
    end if;
end $$;

do $$
begin
    if exists (
        select 1
        from information_schema.columns
        where table_schema = 'public'
          and table_name = 'pull_requests'
          and column_name = 'author'
          and data_type = 'uuid'
    ) then
        alter table pull_requests
            alter column author type text using author::text;
    end if;
end $$;

do $$
begin
    if exists (
        select 1
        from information_schema.columns
        where table_schema = 'public'
          and table_name = 'pull_requests'
          and column_name = 'task'
    ) then
        alter table pull_requests drop column task;
    end if;
end $$;

drop table if exists pr_comments;
drop table if exists pr_reviews;
drop table if exists task_event_prs;
drop table if exists task_event_git_pushes;
drop table if exists task_event_comment_changes;
drop table if exists task_event_comments;
drop table if exists task_events;

do $$
begin
    drop type if exists task_event_comment_change_field;
exception
    when undefined_object then null;
end $$;

do $$
begin
    drop type if exists task_event_type;
exception
    when undefined_object then null;
end $$;