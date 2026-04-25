alter table task_event_git_pushes add column branch text not null default '';
alter table pull_requests         add column branch text not null default '';
