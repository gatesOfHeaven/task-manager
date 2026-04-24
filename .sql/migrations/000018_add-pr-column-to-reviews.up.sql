alter table pr_reviews
add column pr uuid;

update pr_reviews r
set pr = pr_map.pr
from (
    select
        r2.id as review_id,
        tpr.pr as pr
    from pr_reviews r2
    join task_events te on te.id = r2.event
    join task_event_prs tpr on tpr.event = te.id
) pr_map
where r.id = pr_map.review_id;

alter table pr_reviews
alter column pr set not null;

alter table pr_reviews
add constraint pr_reviews_pr_fkey
foreign key (pr) references pull_requests(id) on delete cascade;