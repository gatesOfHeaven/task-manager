alter table pr_reviews
drop constraint if exists pr_reviews_event_fkey;

alter table pr_reviews
drop column if exists pr;