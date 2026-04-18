-- 1.1 tags: make organization_id nullable, add user_id, enforce exactly one owner
ALTER TABLE tags
    ALTER COLUMN organization_id DROP NOT NULL,
    ADD COLUMN user_id uuid references users(id) on delete cascade;

ALTER TABLE tags
    ADD CONSTRAINT chk_tag_owner CHECK (
        (organization_id IS NOT NULL AND user_id IS NULL) OR
        (organization_id IS NULL     AND user_id IS NOT NULL)
    );

-- 1.2 statuses: make organization and created_by nullable, add is_default
ALTER TABLE statuses
    ALTER COLUMN organization DROP NOT NULL,
    ALTER COLUMN created_by   DROP NOT NULL,
    ADD COLUMN is_default boolean NOT NULL DEFAULT false;

ALTER TABLE statuses
    ADD CONSTRAINT chk_status_owner CHECK (
        (is_default = true  AND organization IS NULL     AND created_by IS NULL) OR
        (is_default = false AND organization IS NOT NULL AND created_by IS NULL) OR
        (is_default = false AND organization IS NULL     AND created_by IS NOT NULL)
    );

-- 1.3 seed system statuses
INSERT INTO statuses (name, description, is_default)
VALUES
    ('Opened',      'Task has been opened',      true),
    ('In Progress', 'Task is in progress',       true),
    ('Done',        'Task has been completed',   true);
