create table users (
    id bigserial primary key,
    name varchar(255) not null,
    email varchar(255) not null unique check (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),
    password text default null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table teams (
    id bigserial primary key,
    key varchar(255) not null unique check (key ~* '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name varchar(255) not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table team_projects (
    id bigserial primary key,
    team_id bigint not null references teams(id) on delete cascade,
    name varchar(255) not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),

    unique (team_id, name)
);

create table project_repositories (
    id bigserial primary key,
    team_project_id bigint not null references team_projects(id) on delete cascade,
    url varchar(255) not null,
    api_host varchar(255) not null,
    access_token varchar(255) not null,
    strategy varchar(255) not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table team_roles (
    id bigserial primary key,ы
    team_id bigint not null references teams(id) on delete cascade,
    name varchar(255) not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table team_statuses (
    id bigserial primary key,
    team_id bigint not null references teams(id) on delete cascade,
    name varchar(255) not null,
    order_index int not null,
    ui_class varchar(255) not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),

    unique (team_id, name, order_index)
);

create table team_members (
    id bigserial primary key,
    role_id bigint not null references team_roles(id) on delete cascade,
    user_id bigint not null references users(id) on delete cascade,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),

    unique (role_id, user_id)
);

create table tickets (
    id bigserial primary key,
    team_id bigint not null references teams(id) on delete cascade,
    title varchar(255) not null,
    description text,
    author_id bigint not null references users(id) on delete set null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table ticket_statuses (
    id bigserial primary key,
    ticket_id bigint not null references tickets(id) on delete cascade,
    status_id bigint not null references team_statuses(id) on delete set null,
    initiator_id bigint not null references users(id) on delete set null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table team_ticket_roles (
    id bigserial primary key,
    team_id bigint not null references teams(id) on delete cascade,
    name varchar(255) not null,
    ui_class varchar(255) not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),

    unique (team_id, name)
);

create table ticket_roles (
    id bigserial primary key,
    team_ticket_role_id bigint not null references team_ticket_roles(id) on delete cascade,
    ticket_id bigint not null references tickets(id) on delete cascade,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table ticket_comments (
    id bigserial primary key,
    ticket_id bigint not null references tickets(id) on delete cascade,
    author_id bigint not null references users(id) on delete set null,
    content text not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);