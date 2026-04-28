do $$
begin
    create type pr_finish_state as enum (
        'merged',
        'closed'
    );
exception
    when duplicate_object then null;
end $$;

alter type task_event_type add value if not exists 'pr:finish';

create table if not exists pr_finishes (
    id         uuid            primary key default gen_random_uuid(),
    event      uuid            not null references task_events(id) on delete cascade,
    pr         uuid            not null references pull_requests(id) on delete cascade,
    initiator  uuid            not null references users(id) on delete restrict,
    state      pr_finish_state not null,
    created_at timestamptz     not null default now()
);
