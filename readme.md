## Quick start

```bash
# 1. Create shared docker network
docker network create mynet

# 2. Copy env and fill in values
cp .env.example .env

# 3. Start database + dbgate
docker-compose -f db-compose.yml up -d

# 4. Run migrations
make migrate-up

# 5. Generate sqlc code
make sqlc

# 6. Start auth service
docker-compose -f auth-compose.yml up -d

# 7. Start app
docker-compose -f app-compose.yml up
```

---

## Migrations

Uses [golang-migrate](https://github.com/golang-migrate/migrate).

```bash
# Create a new migration
make migrate-create name=add_users_table

# Apply all pending migrations
make migrate-up

# Roll back last migration
make migrate-down

# Roll back everything
make migrate-drop

# Show current version
make migrate-version
```

Migration files live in `.sql/migrations/` and follow the pattern:
```
000001_init_schema.up.sql
000001_init_schema.down.sql
```

---

## Code generation

```bash
# Generate sqlc database access layer
make sqlc
```

Generated code is written to `./internal/db/`.

---

## Project structure

```
/
├── .sql/
│   ├── schema.sql          # sqlc schema source
│   ├── init.sql            # postgres init script (mounted in docker)
│   ├── migrations/         # golang-migrate migration files
│   │   ├── 000001_init_schema.up.sql
│   │   └── 000001_init_schema.down.sql
│   └── queries/            # sqlc query definitions
│       ├── users.sql
│       ├── organizations.sql
│       ├── organization_roles.sql
│       ├── organization_members.sql
│       ├── projects.sql
│       ├── project_roles.sql
│       ├── project_members.sql
│       ├── sprints.sql
│       ├── repositories.sql
│       ├── pull_requests.sql
│       ├── pr_reviews.sql
│       ├── pr_comments.sql
│       ├── statuses.sql
│       ├── tasks.sql
│       ├── task_assignees.sql
│       ├── tags.sql
│       ├── task_tags.sql
│       ├── plugins.sql
│       ├── oauth_accounts.sql
│       └── plugin_subscriptions.sql
├── internal/
│   ├── db/                 # sqlc generated code
│   ├── endpoints/          # rest api endpoints
│   │   └── auth/
│   ├── resources/          # types and utils
│   │   ├── dtos/           # business logic types
│   │   └── schemas/        # request/response types
│   └── integrations/       # external services
│       └── auth.go         # keycloak srvice
├── pkg/
│   ├── cryptolib/          # cryptography operations
│   ├── httplib/            # fasthttp wrapper
│   ├── envlib/             # environment variables
│   ├── dblib/              # PostgreSQL connection
│   ├── redislib/           # Redis connection
│   └── loglib/             # logging
├── db-compose.yml
├── auth-compose.yml
├── app-compose.yml
├── sqlc.yml
└── makefile
```
