CREATE TABLE org_invites (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id     UUID        NOT NULL REFERENCES organizations(id),
    user_id    UUID        NOT NULL REFERENCES users(id),
    role_id    UUID        NOT NULL REFERENCES organization_roles(id),
    invited_by UUID        NOT NULL REFERENCES users(id),
    token      TEXT        NOT NULL UNIQUE,
    status     TEXT        NOT NULL DEFAULT 'pending',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX org_invites_pending_unique
    ON org_invites(org_id, user_id)
    WHERE status = 'pending';
