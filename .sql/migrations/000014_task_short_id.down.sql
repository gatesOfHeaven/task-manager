DROP INDEX IF EXISTS projects_organization_code_unique;

ALTER TABLE projects
  DROP COLUMN IF EXISTS code,
  DROP COLUMN IF EXISTS task_counter;

ALTER TABLE tasks
  DROP COLUMN IF EXISTS task_number;
