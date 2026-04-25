alter table pull_requests rename column branch to source_branch;
alter table pull_requests add column target_branch text not null default '';
