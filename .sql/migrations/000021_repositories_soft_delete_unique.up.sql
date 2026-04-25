alter table repositories drop constraint repositories_project_githost_type_internal_id_key;
alter table repositories drop constraint repositories_project_githost_type_name_key;

create unique index repositories_project_githost_type_internal_id_active
    on repositories (project, githost_type, internal_id)
    where deleted_at is null;

create unique index repositories_project_githost_type_name_active
    on repositories (project, githost_type, name)
    where deleted_at is null;
