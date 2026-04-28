# Infrastructure Documentation - Quick Reference

## Documentation Files Overview

This directory contains comprehensive infrastructure and deployment documentation for the StackView Task Manager application. Choose the document that best suits your needs:

### For Your Diploma Paper

**📄 [METHODOLOGY_INFRASTRUCTURE.md](METHODOLOGY_INFRASTRUCTURE.md)** — **START HERE**

Academic-style document formatted for inclusion in your diploma paper. Contains:
- Infrastructure overview with proper academic framing
- Deployment methodology and key design decisions
- Suitable for "Infrastructure Methodology" or "System Architecture" section of your paper
- ~2500 words, fully self-contained
- Includes rationale table for architectural choices

**Recommended usage**: Copy sections directly into your paper or use as basis for your infrastructure chapter.

---

### For Technical Implementation

**📄 [INFRASTRUCTURE.md](INFRASTRUCTURE.md)** — **COMPREHENSIVE GUIDE**

Complete technical documentation covering all aspects of the infrastructure. Contains:
- Detailed architecture breakdown of all services
- Docker Compose file-by-file analysis
- Networking topology and routing configuration
- Service interdependencies and startup ordering
- Development and production workflows
- Recommended monitoring and security enhancements
- 12 major sections with diagrams and examples

**Recommended usage**: Reference guide for understanding the entire system, onboarding new team members, troubleshooting, or planning infrastructure changes.

**📄 [CI-CD_PIPELINE.md](CI-CD_PIPELINE.md)** — **DEPLOYMENT WORKFLOW**

Detailed explanation of continuous integration and deployment pipeline. Contains:
- GitHub Actions workflow configuration breakdown
- Self-hosted runner setup and operation
- Secrets management practices
- Deployment dependency chains
- Rollback procedures and disaster recovery
- Troubleshooting guide with common issues and solutions

**Recommended usage**: Reference for deployment operations, debugging CI/CD issues, or implementing deployment improvements.

---

## Architecture at a Glance

```
┌─────────────────────────────────────────────────────────────┐
│         DigitalOcean Droplet (Single VM)                   │
│  IP: <your-ip> | Domain: stackview.me (Namecheap)          │
└─────────────────────────────────────────────────────────────┘
                          │
                    DNS A Records
                  ┌─────────────────┐
                  │ *.stackview.me  │ (Namecheap)
                  └────────┬────────┘
                           │
        ┌──────────────────┴──────────────────┐
        │      Caddy Reverse Proxy            │
        │   (Ports 80/443, SSL/TLS)           │
        └──┬──────────────────────────────────┘
           │
     Docker Network (mynet)
           │
    ┌──────┴──────┬───────────┬───────────┬────────────┐
    │             │           │           │            │
    ▼             ▼           ▼           ▼            ▼
┌────────┐  ┌────────────┐ ┌───────┐ ┌─────────┐ ┌──────────┐
│  app   │  │ keycloak   │ │redis  │ │postgres │ │  minio   │
│:8000   │  │ :8080      │ │       │ │:5432    │ │ :9000/01 │
└────────┘  └────────────┘ └───────┘ └─────────┘ └──────────┘

Public Routes:
api.stackview.me        → app:8000
auth.stackview.me       → keycloak:8080
db.stackview.me         → dbgate:3000
s3.stackview.me         → minio:9001 (dashboard)
s3-api.stackview.me     → minio:9000 (API)
stackview.me            → devstack-front:3000 (frontend)
```

---

## Key Technologies

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Hosting** | DigitalOcean Droplet | Virtual machine |
| **Orchestration** | Docker Compose | Container orchestration |
| **Reverse Proxy** | Caddy 2 | HTTP/2, SSL/TLS, routing |
| **API Backend** | Go 1.25 | Application server |
| **Database** | PostgreSQL 17 | Relational data storage |
| **Cache** | Redis 7 | Session and cache layer |
| **Object Storage** | MinIO | S3-compatible file storage |
| **Authentication** | Keycloak 25 | OAuth2/OIDC provider |
| **Deployment** | GitHub Actions | CI/CD automation |
| **DNS** | Namecheap | Domain registration & DNS |

---

## Configuration Files

```
.
├── app-compose.yml          # Go app, migrations, sqlc, redis
├── auth-compose.yml         # Keycloak OAuth2/OIDC
├── db-compose.yml           # PostgreSQL, MinIO, DBGate
├── proxy-compose.yml        # Caddy reverse proxy
├── Caddyfile                # Hostname → Service routing
├── .env                     # Environment configuration (secrets)
├── dockerfile               # Multi-stage Go build
└── .github/workflows/
    └── main.yml             # GitHub Actions CI/CD pipeline
```

---

## Quick Commands

### Local Development

```bash
# Create Docker network
docker network create mynet

# Start databases
docker compose -f db-compose.yml up -d

# Start auth (uses database)
docker compose -f auth-compose.yml up -d

# Start app (runs migrations, generates code)
docker compose -f app-compose.yml up

# In another terminal: start proxy
docker compose -f proxy-compose.yml up -d

# Access services
curl http://localhost:8000/health                    # API
open http://localhost:9000 (MinIO - localhost:9001)  # S3 dashboard
open http://localhost:8080 (Keycloak)                # Auth
```

### Production (Droplet)

```bash
# Check deployment status
ssh root@<droplet-ip>
docker compose -f app-compose.yml ps

# View logs
docker compose -f app-compose.yml logs -f app

# Manual deployment (if needed)
cd /root/task-manager
git pull
docker compose -f app-compose.yml up -d --build
docker image prune -f

# Verify services
curl https://api.stackview.me/health
curl https://auth.stackview.me
```

---

## Service Ports Reference

| Service | Container Port | Public Route | Internal Use |
|---------|---|---|---|
| API | 8000 | api.stackview.me | - |
| Keycloak | 8080 | auth.stackview.me | - |
| PostgreSQL | 5432 | - | postgres:5432 |
| Redis | 6379 | - | redis:6379 |
| MinIO API | 9000 | s3-api.stackview.me | minio:9000 |
| MinIO Dashboard | 9001 | s3.stackview.me | - |
| DBGate | 3000 | db.stackview.me | - |
| Caddy | 80/443 | HTTP/HTTPS | - |

---

## Deployment Flow

```
Developer Action:
  git push main
    │
    ↓
GitHub Webhook:
  Triggers workflow in repository
    │
    ↓
Self-Hosted Runner (on Droplet):
  ├─ Checkout code from main branch
  ├─ Inject secrets from GitHub Actions Secrets
  ├─ Generate SQLC code (type-safe DB code generation)
  ├─ Build Docker image (multi-stage: golang → alpine)
  ├─ Run migrations (update database schema)
  ├─ Start services (docker compose up -d --build)
  └─ Cleanup (remove old Docker images)
    │
    ↓
Live Update:
  ✓ New API version at api.stackview.me
  ✓ Zero-downtime (old container → new container)
  ✓ Database migrations already applied
```

---

## Environment Variables (.env)

```bash
# Database
DB_NAME=taskmanager
DB_USERNAME=postgres
DB_PASSWORD=<your-secure-password>
DB_PORT=5432
DB_HOST=postgres

# Redis
REDIS_HOST=redis

# MinIO
MINIO_ENDPOINT=minio:9000
MINIO_PUBLIC_ENDPOINT=<droplet-ip>:9000

# Keycloak
KEYCLOAK_ADMIN_USERNAME=admin
KEYCLOAK_ADMIN_PASSWORD=<your-secure-password>
KEYCLOAK_PORT=8080

# System
TZ=UTC
```

---

## Key Architectural Decisions & Why

| Decision | Advantage | Trade-off |
|----------|-----------|-----------|
| **Single DigitalOcean Droplet** | Simple management, predictable costs | No redundancy, single point of failure |
| **Docker Compose** | Easy local dev, simple ops | Not suitable for multi-server scaling |
| **Self-hosted GitHub Actions** | Fast CI/CD, no external costs | Requires Droplet resources during builds |
| **Caddy proxy** | Auto SSL/TLS, minimal config | Less flexible than nginx for advanced routing |
| **PostgreSQL + MinIO + Redis** | Mature, proven, good Go support | Operational overhead vs managed services |
| **Multi-stage Docker build** | Smaller images, better security | Slightly longer build times |

---

## Security Model

```
┌────────────────────────────────────┐
│   HTTPS (Public Internet)          │
│   Port 80/443 → Caddy              │
└─────────────────┬──────────────────┘
                  │
┌─────────────────▼──────────────────┐
│   Docker Network (mynet)            │
│   Internal DNS & Communication      │
│   All services isolated from host   │
└────────────────────────────────────┘

- Database: Localhost-only (no external access)
- Secrets: Injected at runtime, never in code
- Containers: Run as non-root user
- SSL/TLS: Automatic via Let's Encrypt
- Credentials: Stored in GitHub Actions Secrets
```

---

## Common Operational Tasks

### Adding a New Service

1. Create compose file (e.g., `cache-compose.yml`)
2. Add to Docker network: `external: true` for `mynet`
3. Update Caddyfile if public route needed
4. Document in INFRASTRUCTURE.md
5. Test locally with all compose files
6. Push to main → automatic deployment

### Updating Environment Variables

1. Edit `.env` file on Droplet
2. Update corresponding GitHub Actions Secret
3. Run `docker compose up -d --build` to apply

### Viewing Logs

```bash
# Real-time logs for all services
docker compose -f app-compose.yml logs -f

# Specific service
docker compose -f app-compose.yml logs -f app

# Last N lines
docker compose -f app-compose.yml logs --tail=50 app
```

### Database Operations

```bash
# Access PostgreSQL directly
docker exec postgres psql -U postgres -d taskmanager

# Run migrations manually
docker run --rm -v $(pwd)/.sql/migrations:/migrations \
  migrate/migrate -path /migrations \
  -database "postgresql://user:pass@postgres:5432/taskmanager?sslmode=disable" up

# Backup database
docker exec postgres pg_dump -U postgres taskmanager > backup.sql
```

---

## Monitoring Dashboards

| URL | Purpose |
|---|---|
| api.stackview.me | Main API (check response times, errors) |
| auth.stackview.me | Keycloak admin console |
| db.stackview.me | DBGate database browser |
| s3.stackview.me | MinIO console (file storage) |

---

## For Your Paper

### What to Include

1. **System Overview**: Use diagram from [METHODOLOGY_INFRASTRUCTURE.md](METHODOLOGY_INFRASTRUCTURE.md) section 3
2. **Architecture Justification**: Table of design decisions (section 10 of [INFRASTRUCTURE.md](INFRASTRUCTURE.md))
3. **Deployment Automation**: Overview from [CI-CD_PIPELINE.md](CI-CD_PIPELINE.md) workflow section
4. **Scalability Discussion**: Mention single-droplet current state, multi-server potential
5. **Security Measures**: Network isolation, SSL/TLS, secrets management (section 12 of [INFRASTRUCTURE.md](INFRASTRUCTURE.md))

### Suggested Paper Structure

```
3. System Architecture
   3.1 Infrastructure Overview (from METHODOLOGY)
   3.2 Service Architecture (from INFRASTRUCTURE)
   3.3 Deployment Methodology (from CI-CD)
   3.4 Design Decisions & Trade-offs (from INFRASTRUCTURE section 10)

4. Deployment & Operations
   4.1 Continuous Integration/Deployment (from CI-CD)
   4.2 Environment Configuration (from INFRASTRUCTURE section 8)
   4.3 Data Persistence & Security (from INFRASTRUCTURE section 7)
```

---

## Getting Help

- **Infrastructure questions**: See [INFRASTRUCTURE.md](INFRASTRUCTURE.md)
- **Deployment issues**: See [CI-CD_PIPELINE.md](CI-CD_PIPELINE.md) troubleshooting
- **Paper writing**: Use [METHODOLOGY_INFRASTRUCTURE.md](METHODOLOGY_INFRASTRUCTURE.md)
- **Local development**: See [INFRASTRUCTURE.md](INFRASTRUCTURE.md) section 9

---

**Last Updated**: April 2026  
**Project**: StackView Task Manager  
**Infrastructure**: DigitalOcean Droplet + Docker Compose
