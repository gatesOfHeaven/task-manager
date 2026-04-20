ALTER TABLE projects
  DROP CONSTRAINT IF EXISTS projects_organization_code_unique,
  DROP COLUMN IF EXISTS code,
  DROP COLUMN IF EXISTS task_counter;

ALTER TABLE tasks
  DROP COLUMN IF EXISTS task_number;
