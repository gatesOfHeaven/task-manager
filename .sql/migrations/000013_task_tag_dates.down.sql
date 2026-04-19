alter table tasks
    drop column if exists end_date,
    drop column if exists start_date,
    drop column if exists tag_id;
