alter table pull_requests drop column target_branch;
alter table pull_requests rename column source_branch to branch;
