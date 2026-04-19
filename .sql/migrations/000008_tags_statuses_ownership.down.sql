-- Reverse 1.3
DELETE FROM statuses WHERE is_default = true;

-- Reverse 1.2
ALTER TABLE statuses
    DROP CONSTRAINT chk_status_owner,
    DROP COLUMN is_default,
    ALTER COLUMN organization SET NOT NULL,
    ALTER COLUMN created_by   SET NOT NULL;

-- Reverse 1.1
ALTER TABLE tags
    DROP CONSTRAINT chk_tag_owner,
    DROP COLUMN user_id,
    ALTER COLUMN organization_id SET NOT NULL;
