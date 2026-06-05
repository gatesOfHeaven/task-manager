-- ============================================================
-- ENUMS
-- ============================================================

create type org_permission as enum (
    'org:read',
    'org:update',
    'org:delete',
    'org:statistics',
    'org:manage_integrations',
    'org:manage_tags',
    'org:manage_status'
);

create type org_members_permission as enum (
    'members:read',
    'members:invite',
    'members:update',
    'members:delete',
    'members:manage_status'
);

create type org_roles_permission as enum (
    'roles:read',
    'roles:create',
    'roles:update',
    'roles:delete',
    'roles:assign'
);

create type member_status as enum (
    'active',
    'inactive'
);

create type pr_review_author_type as enum (
    'ai',
    'human'
);

create type pr_review_state as enum (
    'approved',
    'changes_requested',
    'commented'
);

create type pr_finish_state as enum (
    'merged',
    'closed'
);

create type project_permission as enum (
    'project:create',
    'project:read',
    'project:update',
    'project:delete',
    'project:read_repositories',
    'project:manage_members',
    'project:manage_roles',
    'project:manage_sprints',
    'project:manage_repositories',
    'project:manage_plugins',
    'doc:read',
    'doc:write'
);

create type doc_editor_type as enum (
    'user',
    'ai'
);

create type task_permission as enum (
    'task:create',
    'task:read',
    'task:update',
    'task:delete',
    'task:assign',
    'task:manage_tags'
);

create type githost_type as enum (
    'gitlab',
    'github'
);

create type repository_permission as enum (
    'repository:read',
    'repository:update',
    'repository:delete',
    'repository:rotate_secret'
);

create type pr_permission as enum (
    'pr:edit',
    'pr:finish'
);

create type plugin_event_type as enum (
    'task_created',
    'task_updated',
    'task_deleted',
    'pr_merged',
    'pr_opened',
    'pr_closed',
    'pr_reviewed'
);

create type task_event_type as enum (
    'comment',
    'git:push',
    'pr:opened',
    'pr:closed',
    'pr:review'
);

create type task_event_comment_change_field as enum (
    'sprint',
    'title',
    'description',
    'status',
    'assignee',
    'parent',
    'tag',
    'start_date',
    'end_date'
);

-- ============================================================
-- USERS
-- ============================================================

create table users (
    id              uuid        primary key default gen_random_uuid(),
    name            text        not null,
    email           text        not null unique,
    hashed_password text,
    email_verified  bool        not null default false,
    created_at      timestamptz not null default now()
);

-- ============================================================
-- OAUTH_ACCOUNTS
-- ============================================================

create table oauth_accounts (
    id            uuid        primary key default gen_random_uuid(),
    user_id       uuid        not null references users(id) on delete cascade,
    provider      text        not null,
    access_token  text        not null,
    refresh_token text,
    created_at    timestamptz not null default now(),
    deleted_at    timestamptz
);

-- ============================================================
-- ORGANIZATIONS
-- ============================================================

create table organizations (
    id          uuid        primary key default gen_random_uuid(),
    owner       uuid        not null references users(id) on delete restrict,
    name        text        not null,
    description text,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz,
    deleted_at  timestamptz
);

-- ============================================================
-- ORGANIZATION_ROLES
-- ============================================================

create table organization_roles (
    id                  uuid                       primary key default gen_random_uuid(),
    organization        uuid                       not null references organizations(id) on delete cascade,
    name                text                       not null,
    org_permissions     org_permission[]           not null default '{}',
    members_permissions org_members_permission[]   not null default '{}',
    roles_permissions   org_roles_permission[]     not null default '{}',
    created_at          timestamptz                not null default now(),
    updated_at          timestamptz,
    deleted_at          timestamptz
);

-- ============================================================
-- ORGANIZATION_MEMBERS
-- ============================================================

create table organization_members (
    id           uuid          primary key default gen_random_uuid(),
    organization uuid          not null references organizations(id) on delete cascade,
    "user"       uuid          not null references users(id) on delete cascade,
    role         uuid          not null references organization_roles(id) on delete restrict,
    status       member_status not null default 'active',
    created_at   timestamptz   not null default now(),
    updated_at   timestamptz,
    deleted_at   timestamptz,

    unique (organization, "user")
);

-- ============================================================
-- PROJECTS
-- ============================================================

create table projects (
    id           uuid        primary key default gen_random_uuid(),
    organization uuid        not null references organizations(id) on delete cascade,
    owner        uuid        not null references organization_members(id) on delete restrict,
    name         text        not null,
    description  text,
    code         varchar(10) not null default '',
    task_counter int         not null default 0,
    created_at   timestamptz not null default now(),
    updated_at   timestamptz,
    deleted_at   timestamptz,

    unique (organization, code)
);

-- ============================================================
-- PROJECT_ROLES
-- ============================================================

create table project_roles (
    id                     uuid                    primary key default gen_random_uuid(),
    project                uuid                    not null references projects(id) on delete cascade,
    name                   text                    not null,
    permissions            project_permission[]    not null default '{project:read}'::project_permission[],
    task_permissions       task_permission[]       not null default '{task:read}'::task_permission[],
    repository_permissions repository_permission[] not null default '{repository:read}'::repository_permission[],
    pr_permissions         pr_permission[]         not null default '{}'::pr_permission[],
    created_at             timestamptz             not null default now(),
    updated_at             timestamptz,
    deleted_at             timestamptz
);

-- ============================================================
-- PROJECT_MEMBERS
-- ============================================================

create table project_members (
    id         uuid          primary key default gen_random_uuid(),
    project    uuid          not null references projects(id) on delete cascade,
    "user"     uuid          not null references users(id) on delete cascade,
    role       uuid          not null references project_roles(id) on delete restrict,
    status     member_status not null default 'active',
    created_at timestamptz   not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz,

    unique (project, "user")
);

-- ============================================================
-- SPRINTS
-- ============================================================

create table sprints (
    id          uuid        primary key default gen_random_uuid(),
    project     uuid        not null references projects(id) on delete cascade,
    name        text        not null,
    description text,
    start_date  timestamptz not null,
    end_date    timestamptz not null,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz,
    deleted_at  timestamptz
);

-- ============================================================
-- REPOSITORIES
-- ============================================================

create table repositories (
    id                uuid                    primary key default gen_random_uuid(),
    project           uuid                    not null references projects(id) on delete cascade,
    githost_type      githost_type            not null,
    githost_url       text                    not null,
    internal_id       int                     not null,
    name              text                    not null,
    secret_key        text,
    secret_expires_at timestamptz,
    default_branch    text,
    created_at        timestamptz             not null default now(),
    updated_at        timestamptz,
    deleted_at        timestamptz
);

-- ============================================================
-- STATUSES
-- ============================================================

create table statuses (
    id           uuid        primary key default gen_random_uuid(),
    created_by   uuid        references users(id) on delete restrict,
    organization uuid        references organizations(id) on delete cascade,
    is_default   boolean     not null default false,
    name         text        not null,
    description  text,
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now(),
    deleted_at   timestamptz,

    constraint chk_status_owner check (
        (is_default = true  AND organization IS NULL     AND created_by IS NULL) OR
        (is_default = false AND organization IS NOT NULL AND created_by IS NULL) OR
        (is_default = false AND organization IS NULL     AND created_by IS NOT NULL)
    )
);

-- ============================================================
-- TASKS
-- ============================================================

create table tasks (
    id          uuid        primary key default gen_random_uuid(),
    sprint      uuid        references sprints(id) on delete set null,
    parent      uuid        references tasks(id) on delete set null,
    created_by  uuid        not null references users(id) on delete restrict,
    title       text        not null,
    status      uuid        not null references statuses(id) on delete restrict,
    description text,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz,
    deleted_at  timestamptz,
    tag_id      uuid        references tags(id) on delete set null,
    start_date  date,
    end_date    date,
    task_number int
);

-- ============================================================
-- PULL_REQUESTS
-- ============================================================

create table pull_requests (
    id                  uuid        primary key default gen_random_uuid(),
    repository          uuid        not null references repositories(id) on delete cascade,
    external_pr_number  int         not null,
    author              uuid        not null references users(id) on delete restrict,
    task                uuid        null references tasks(id) on delete cascade,
    name                text        not null,
    description         text        not null default '',
    state               text        not null,
    source_branch       text        not null,
    target_branch       text        not null,
    created_at          timestamptz not null default now(),
    updated_at          timestamptz,
    deleted_at          timestamptz,

    unique (repository, external_pr_number)
);

-- ============================================================
-- TASK_EVENTS
-- ============================================================

create table task_events (
    id         uuid             primary key default gen_random_uuid(),
    task       uuid             not null references tasks(id) on delete cascade,
    type       task_event_type  not null,
    created_at timestamptz      not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

-- ============================================================
-- TASK_EVENT_COMMENTS
-- ============================================================

create table task_event_comments (
    id         uuid        primary key default gen_random_uuid(),
    event      uuid        not null references task_events(id) on delete cascade,
    "user"     uuid        not null references users(id) on delete restrict,
    content    text,
    created_at timestamptz not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

-- ============================================================
-- TASK_EVENT_COMMENT_CHANGES
-- ============================================================

create table task_event_comment_changes (
    id         uuid                             primary key default gen_random_uuid(),
    comment    uuid                             not null references task_event_comments(id) on delete cascade,
    field      task_event_comment_change_field  not null,
    old_value  text,
    new_value  text,
    created_at timestamptz                      not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

-- ============================================================
-- TASK_EVENT_GIT_PUSHES
-- ============================================================

create table task_event_git_pushes (
    id                  uuid          primary key default gen_random_uuid(),
    event               uuid          not null references task_events(id) on delete cascade,
    repository          uuid          references repositories(id) on delete cascade,
    last_commit         character(40) not null,
    last_commit_message text          not null,
    total_commits_count int,
    git_user_id         int           not null,
    git_user_name       text,
    git_user_username   text          not null,
    git_user_email      text,
    git_user_avatar_url text,
    branch              text          not null,
    created_at          timestamptz   not null default now(),
    updated_at          timestamptz,
    deleted_at          timestamptz
);

-- ============================================================
-- TASK_EVENT_PRS
-- ============================================================

create table task_event_prs (
    id         uuid        primary key default gen_random_uuid(),
    event      uuid        not null references task_events(id) on delete cascade,
    pr         uuid        not null references pull_requests(id) on delete cascade,
    created_at timestamptz not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

-- ============================================================
-- PR_REVIEWS
-- ============================================================

create table pr_reviews (
    id          uuid                  primary key default gen_random_uuid(),
    event       uuid                  references task_events(id) on delete cascade,
    pr          uuid                  not null references pull_requests(id) on delete cascade,
    author      uuid                  references users(id) on delete set null,
    author_type pr_review_author_type not null,
    state       pr_review_state       not null,
    summary     text,
    created_at  timestamptz           not null default now(),
    updated_at  timestamptz,
    deleted_at  timestamptz,

    constraint chk_author_nullable check (
        (author_type = 'ai' and author is null) or
        (author_type = 'human' and author is not null)
    )
);

-- ============================================================
-- PR_FINISHES
-- ============================================================

create table pr_finishes (
    id        uuid             primary key default gen_random_uuid(),
    event     uuid             not null references task_events(id) on delete cascade,
    pr        uuid             not null references pull_requests(id) on delete cascade,
    initiator uuid             not null references users(id) on delete restrict,
    state     pr_finish_state  not null,
    created_at timestamptz     not null default now()
);

-- ============================================================
-- PR_COMMENTS
-- ============================================================

create table pr_comments (
    id         uuid        primary key default gen_random_uuid(),
    pr_review  uuid        not null references pr_reviews(id) on delete cascade,
    file_path  text        not null,
    line       int         not null,
    comment    text        not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz,
    deleted_at timestamptz
);

-- ============================================================
-- TASK_ASSIGNEES
-- ============================================================

create table task_assignees (
    task_id    uuid        not null references tasks(id) on delete cascade,
    user_id    uuid        not null references users(id) on delete cascade,
    created_at timestamptz not null default now(),

    primary key (task_id, user_id)
);

-- ============================================================
-- TAGS
-- ============================================================

create table tags (
    id              uuid        primary key default gen_random_uuid(),
    organization_id uuid        references organizations(id) on delete cascade,
    user_id         uuid        references users(id) on delete cascade,
    name            text        not null,
    color           text        not null,
    created_at      timestamptz not null default now(),
    deleted_at      timestamptz,

    constraint chk_tag_owner check (
        (organization_id IS NOT NULL AND user_id IS NULL) OR
        (organization_id IS NULL     AND user_id IS NOT NULL)
    )
);

-- ============================================================
-- TASK_TAGS
-- ============================================================

create table task_tags (
    task_id uuid not null references tasks(id) on delete cascade,
    tag_id  uuid not null references tags(id) on delete cascade,

    primary key (task_id, tag_id)
);

-- ============================================================
-- PLUGINS
-- ============================================================

create table plugins (
    id          uuid        primary key default gen_random_uuid(),
    owner       uuid        not null references users(id) on delete cascade,
    name        text        not null,
    webhook_url text        not null,
    secret      text        not null,
    scope       text[]      not null,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz,
    deleted_at  timestamptz
);

-- ============================================================
-- PLUGIN_SUBSCRIPTIONS
-- ============================================================

create table plugin_subscriptions (
    plugin_id  uuid             not null references plugins(id) on delete cascade,
    event_type plugin_event_type not null,
    created_at timestamptz       not null default now(),

    primary key (plugin_id, event_type)
);

-- ============================================================
-- ORG_INVITES
-- ============================================================

create table org_invites (
    id         uuid        primary key default gen_random_uuid(),
    org_id     uuid        not null references organizations(id),
    user_id    uuid        not null references users(id),
    role_id    uuid        not null references organization_roles(id),
    invited_by uuid        not null references users(id),
    token      text        not null unique,
    status     text        not null default 'pending',
    expires_at timestamptz not null,
    created_at timestamptz not null default now()
);

create unique index org_invites_pending_unique
    on org_invites(org_id, user_id)
    where status = 'pending';

-- ============================================================
-- STATUS_PREFERENCES
-- ============================================================

create table status_preferences (
    id        uuid primary key default gen_random_uuid(),
    status_id uuid not null references statuses(id) on delete cascade,
    org_id    uuid references organizations(id) on delete cascade,
    user_id   uuid references users(id) on delete cascade,
    position  int  not null,

    constraint chk_status_preference_owner check (
        (org_id is not null and user_id is null) or
        (org_id is null     and user_id is not null)
    )
);

create unique index status_preferences_status_org_idx
    on status_preferences (status_id, org_id)
    where org_id is not null;

create unique index status_preferences_status_user_idx
    on status_preferences (status_id, user_id)
    where user_id is not null;

CREATE TABLE task_attachments (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    task_id      uuid        NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    uploaded_by  uuid        NOT NULL REFERENCES users(id),
    filename     text        NOT NULL,
    content_type text        NOT NULL,
    minio_key    text        NOT NULL UNIQUE,
    file_size    bigint      NOT NULL,
    status       text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed')),
    created_at   timestamptz NOT NULL DEFAULT now()
);

-- ============================================================
-- DOC_DIRECTORIES
-- ============================================================

create table doc_directories (
    id         uuid        primary key default gen_random_uuid(),
    project    uuid        not null references projects(id) on delete cascade,
    parent     uuid        references doc_directories(id) on delete cascade,
    name       text        not null,
    created_by uuid        not null references users(id) on delete restrict,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

create unique index doc_directories_root_per_project
    on doc_directories (project)
    where parent is null and deleted_at is null;

-- ============================================================
-- DOC_FILES
-- ============================================================

create table doc_files (
    id         uuid        primary key default gen_random_uuid(),
    directory  uuid        not null references doc_directories(id) on delete cascade,
    name       text        not null,
    content    text        not null default '',
    created_by uuid        not null references users(id) on delete restrict,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    deleted_at timestamptz
);

-- ============================================================
-- DOC_FILE_SNAPSHOTS
-- ============================================================

create table doc_file_snapshots (
    id          uuid            primary key default gen_random_uuid(),
    file        uuid            not null references doc_files(id) on delete cascade,
    content     text            not null,
    editor_id   uuid            not null,
    editor_type doc_editor_type not null,
    created_at  timestamptz     not null default now()
);
