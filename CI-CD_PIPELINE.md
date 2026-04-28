# CI/CD Pipeline & Deployment Workflow

## Overview

This document details the continuous integration and continuous deployment (CI/CD) pipeline implemented for the StackView Task Manager application, including GitHub Actions workflow configuration, self-hosted runner setup, deployment strategy, and operational procedures.

---

## GitHub Actions Workflow Configuration

### Trigger Events

```yaml
on:
  push:
    branches: [ main ]
```

The deployment workflow automatically triggers on every commit pushed to the `main` branch, enabling continuous deployment of changes directly to the production environment.

### Runner Configuration

```yaml
runs-on: [self-hosted, backend]
```

The workflow executes on a **self-hosted GitHub Actions runner** deployed on the DigitalOcean Droplet. This configuration:

- Executes jobs directly on the production host without external CI infrastructure
- Eliminates network latency between CI system and deployment target
- Reduces operational complexity by consolidating infrastructure
- Eliminates GitHub Actions compute costs (no managed runner billing)

### Workflow Steps

#### Step 1: Checkout Code

```yaml
- name: Checkout Code
  uses: actions/checkout@v4
```

Retrieves the latest source code from the repository at the commit being deployed.

#### Step 2: Create Environment File

```yaml
- name: Create .env file
  run: echo "${{ secrets.ENV_FILE }}" > .env
```

Injects secrets from GitHub Actions secrets store into an `.env` file. Secrets are stored in the GitHub repository settings and include:

- Database credentials (`DB_USERNAME`, `DB_PASSWORD`)
- Service API keys
- Authentication provider configurations
- Domain certificates (if applicable)

This approach ensures credentials are never stored in version control or committed to the repository.

#### Step 3: Generate SQLC Code

```yaml
- name: Generate SQLC Code
  run: |
    docker run --rm \
      -u $(id -u):$(id -g) \
      -v $(pwd):/app -w /app \
      sqlc/sqlc generate
```

Executes the SQLC code generation tool in a Docker container to generate type-safe database access code from SQL queries. This step:

- Ensures generated code is always up-to-date with latest SQL queries
- Runs in isolation within a container to avoid host environment dependencies
- Maintains consistent build output regardless of local Go versions
- Preserves file ownership (`-u $(id -u):$(id -g)`) to prevent permission issues

#### Step 4: Deploy Application

```yaml
- name: Deploy App
  run: |
    docker compose -f app-compose.yml up -d --build
    docker image prune -f
```

Deploys the application services and cleans up unused images:

- `docker compose -f app-compose.yml up -d --build`:
  - Rebuilds the application container from latest source
  - Starts all services (app, sqlc, migrate, redis)
  - `-d` flag runs in background (detached mode)
  - Automatically restarts dependent services
  - Executes migrations before app startup (due to compose dependency conditions)

- `docker image prune -f`:
  - Removes dangling and unused Docker images
  - Prevents disk space exhaustion over time
  - Force flag (`-f`) skips confirmation prompts in CI environment

---

## Deployment Workflow Diagram

```
Developer: git push main
           │
           ↓
GitHub: Webhook triggers workflow
           │
           ↓
Self-hosted Runner (on Droplet):
           │
           ├─ Checkout code
           │
           ├─ Inject secrets → .env file
           │
           ├─ Generate SQLC code
           │    └─ Runs in sqlc Docker container
           │
           ├─ Build app image
           │    └─ Compiles Go binary in multi-stage build
           │
           ├─ Start services
           │    └─ app, migrate, sqlc, redis all start
           │    └─ migrate runs before app (dependency)
           │
           └─ Cleanup old images
                └─ Frees disk space

Services Running:
    · API available at api.stackview.me
    · Database migrations applied
    · Cache initialized
    · New deployment live
```

---

## Self-Hosted Runner Setup

### Installation

The self-hosted runner is installed on the DigitalOcean Droplet using the GitHub Actions runner application:

```bash
# Download runner
mkdir -p ~/actions-runner && cd ~/actions-runner
curl -o actions-runner-linux-x64-2.x.x.tar.gz \
  -L https://github.com/actions/runner/releases/download/v2.x.x/actions-runner-linux-x64-2.x.x.tar.gz

# Extract and configure
tar xzf actions-runner-linux-x64-2.x.x.tar.gz
./config.sh --url https://github.com/USERNAME/REPO --token TOKEN

# Install and run as service
sudo ./svc.sh install
sudo ./svc.sh start
```

### Configuration

The runner registers with GitHub using repository-specific authentication tokens. Once registered, it appears as an available runner in the repository settings:

```yaml
Settings → Actions → Runners → self-hosted runner (backend)
```

---

## Environment Configuration During Deployment

### Secrets Management

GitHub Actions secrets are stored in the repository and remain encrypted until injected at deployment time:

**Repository Settings → Secrets and variables → Actions**

```
ENV_FILE = (entire .env file as single secret)
```

The `ENV_FILE` secret contains the complete environment configuration:

```
DB_NAME=taskmanager
DB_USERNAME=<secured>
DB_PASSWORD=<secured>
DB_PORT=5432
DB_HOST=postgres
REDIS_HOST=redis
MINIO_ENDPOINT=minio:9000
KEYCLOAK_ADMIN_USERNAME=admin
KEYCLOAK_ADMIN_PASSWORD=<secured>
KEYCLOAK_PORT=8080
TZ=UTC
```

### Secure Secret Injection

During deployment, the workflow injects secrets:

```yaml
run: echo "${{ secrets.ENV_FILE }}" > .env
```

This approach:
- Reads encrypted secret from GitHub Actions
- Writes to local `.env` file (only readable on Droplet)
- Is never logged or exposed in workflow output
- File remains on Droplet and survives Docker operations

---

## Deployment Dependency Chain

### Build-Time Dependencies

```
Source Code
    ↓
Docker Image Build (Multi-stage)
    ├─ Stage 1: golang:1.25-alpine
    │   └─ go mod download → go build
    │
    └─ Stage 2: alpine:latest
        └─ COPY binary from Stage 1

Generated Code
    ↓
sqlc generates type-safe DB code
    └─ Used by app during build
```

### Runtime Dependencies

```
PostgreSQL (must be ready)
    ↓
    ├─ Migrations (create/update schema)
    │   └─ Then app can start
    │
    ├─ Keycloak (connects to postgres)
    │   └─ auth schema
    │
    └─ Application
        └─ Connects to postgres, redis, minio
```

### Service Startup Verification

Docker Compose enforces startup ordering:

```yaml
app:
  depends_on:
    sqlc:
      condition: service_started    # Any output means started
    migrate:
      condition: service_completed_successfully  # Must exit 0
```

---

## Rollback & Recovery Procedures

### Automatic Rollback (Failed Deployment)

If deployment fails:

1. **Step failure detected**: CI/CD workflow reports failure
2. **No service update**: `docker compose up --build` doesn't run
3. **Previous version intact**: Running containers remain unchanged
4. **Manual intervention required**: Developer must fix code and retry

### Manual Rollback (Post-Deployment Issue)

If issues arise after successful deployment:

```bash
# SSH to Droplet
ssh root@<droplet-ip>

# View running containers
docker compose -f app-compose.yml ps

# Check recent logs
docker compose -f app-compose.yml logs app --tail=100

# Restore previous image version
docker compose -f app-compose.yml up -d  # Starts previous image if tag unchanged
# OR manually rollback git
git revert <commit-hash>
git push main  # Triggers new deployment
```

---

## Deployment Monitoring & Debugging

### Workflow Logs

GitHub Actions workflow logs are accessible via:

```
Repository → Actions → Recent Workflow Runs → View workflow logs
```

Logs display:
- Each step execution time
- STDOUT/STDERR output
- Environment variable values (secrets redacted)
- Docker build output
- Deployment success/failure

### Service Health Verification

Post-deployment verification:

```bash
# Check container status
docker compose -f app-compose.yml ps

# View service logs
docker compose -f app-compose.yml logs --follow

# Verify connectivity
curl https://api.stackview.me/health

# Check database migrations applied
docker exec postgres psql -U postgres -d taskmanager -c '\dt'
```

### Docker Image Verification

```bash
# View deployed image
docker images | grep app-manager

# Check image build date
docker inspect <image-id> | grep -i date

# Verify entrypoint
docker inspect <image-id> | grep -A3 Cmd
```

---

## Best Practices & Considerations

### Before Deployment

1. **Test locally** - Run full Docker Compose stack before pushing
2. **Database backup** - Consider backup before production deployment
3. **Code review** - Merge PRs with peer review before main branch
4. **Secrets rotation** - Periodically rotate sensitive credentials

### During Deployment

1. **Monitor workflow** - Check Actions tab for real-time status
2. **Watch logs** - Review Docker output for warnings/errors
3. **Verify connectivity** - Test all public endpoints after deployment

### After Deployment

1. **Smoke test** - Verify critical functionality works
2. **Monitor metrics** - Check application logs for errors
3. **User communication** - Notify stakeholders of deployment

---

## Troubleshooting Common Issues

| Issue | Cause | Solution |
|---|---|---|
| Runner offline | GitHub Actions runner service crashed | SSH to Droplet, restart service: `sudo ./svc.sh start` |
| Secrets not injected | Wrong secret name in workflow | Verify GitHub secret exists and matches `${{ secrets.NAME }}` |
| Build timeout | SQLC generation or Go compilation slow | Increase workflow timeout or optimize dependencies |
| Disk full | Old Docker images accumulate | Run `docker image prune -f` or `docker system prune -a` |
| Migration failure | Schema conflicts or bad migration | Check migration logs: `docker compose logs migrate` |
| Port already in use | Leftover container or service | `docker ps -a`, remove conflicting containers |

---

## Future Improvements

1. **Automated Testing**: Add test execution before deployment
2. **Staging Environment**: Deploy to staging first, then production
3. **Deployment Approval**: Require manual approval before production push
4. **Health Checks Post-Deploy**: Automated verification of service availability
5. **Slack/Email Notifications**: Notify on deployment success/failure
6. **Blue-Green Deployment**: Run new and old versions simultaneously for zero-downtime

---

## Conclusion

The CI/CD pipeline provides automated, continuous deployment of changes to production through GitHub Actions, enabling rapid iteration while maintaining reliability through dependency management, secrets protection, and self-hosted infrastructure. The workflow balances simplicity (few manual steps) with production-grade practices (secure secrets, automatic cleanup, health monitoring).
