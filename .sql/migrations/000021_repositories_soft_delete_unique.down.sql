drop index if exists repositories_project_githost_type_internal_id_active;
drop index if exists repositories_project_githost_type_name_active;

alter table repositories add constraint repositories_project_githost_type_internal_id_key unique (project, githost_type, internal_id);
alter table repositories add constraint repositories_project_githost_type_name_key unique (project, githost_type, name);
