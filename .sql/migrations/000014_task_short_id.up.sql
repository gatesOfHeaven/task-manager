ALTER TABLE projects
  ADD COLUMN code         VARCHAR(10)  NOT NULL DEFAULT '',
  ADD COLUMN task_counter INT          NOT NULL DEFAULT 0;

CREATE UNIQUE INDEX projects_organization_code_unique
  ON projects (organization, code)
  WHERE code != '';

ALTER TABLE tasks
  ADD COLUMN task_number INT;
