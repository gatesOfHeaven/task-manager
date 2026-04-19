alter table tasks
    add column tag_id     uuid references tags(id) on delete set null,
    add column start_date date,
    add column end_date   date;
