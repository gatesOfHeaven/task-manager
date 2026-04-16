-- statuses: make organization nullable
alter table statuses alter column organization drop not null;

-- statuses: add user_id FK
alter table statuses add column if not exists user_id uuid references users(id) on delete cascade;

-- statuses: exactly one of (organization, user_id) must be set
alter table statuses add constraint chk_statuses_owner
    check (
        (organization is not null and user_id is null) or
        (organization is null     and user_id is not null)
    );

-- tags: make organization_id nullable
alter table tags alter column organization_id drop not null;

-- tags: add user_id FK
alter table tags add column if not exists user_id uuid references users(id) on delete cascade;

-- tags: exactly one of (organization_id, user_id) must be set
alter table tags add constraint chk_tags_owner
    check (
        (organization_id is not null and user_id is null) or
        (organization_id is null     and user_id is not null)
    );
