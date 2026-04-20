ALTER TABLE projects
  ADD COLUMN code         VARCHAR(10)  NOT NULL DEFAULT '',
  ADD COLUMN task_counter INT          NOT NULL DEFAULT 0;

ALTER TABLE projects
  ADD CONSTRAINT projects_organization_code_unique UNIQUE (organization, code);

ALTER TABLE tasks
  ADD COLUMN task_number INT;
