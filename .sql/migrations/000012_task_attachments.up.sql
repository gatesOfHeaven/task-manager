CREATE TABLE IF NOT EXISTS task_attachments (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id      uuid        NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    uploaded_by  uuid        NOT NULL REFERENCES users(id),
    filename     text        NOT NULL,
    content_type text        NOT NULL,
    minio_key    text        NOT NULL UNIQUE,
    status       text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed')),
    created_at   timestamptz NOT NULL DEFAULT now()
);
