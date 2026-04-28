# Infrastructure & Deployment Architecture

## Overview

This document describes the infrastructure, deployment strategy, and operational architecture for the StackView Task Manager application. The system is deployed on DigitalOcean using containerized microservices orchestrated through Docker Compose, with domain management through Namecheap and reverse proxy routing via Caddy.

---

## 1. Infrastructure Foundation

### 1.1 Hosting Platform

**DigitalOcean Droplet** serves as the primary compute resource for the entire application stack. The Droplet provides:

- Isolated virtual compute environment with fixed CPU, memory, and storage allocation
- Root access for system configuration and container runtime management
- Network isolation through DigitalOcean's virtual private cloud (VPC)
- Built-in firewall and DDoS protection
- SSH-based access for secure remote management

### 1.2 Domain & DNS Strategy

The infrastructure uses a multi-level domain hierarchy:

| Domain Level | Purpose | Provider |
|---|---|---|
| `stackview.me` | Root domain | Namecheap |
| `*.stackview.me` | Wildcard for service routing | Namecheap (delegated to Caddy) |
| `api.stackview.me` | API backend | Caddy reverse proxy |
| `auth.stackview.me` | Authentication (Keycloak) | Caddy reverse proxy |
| `db.stackview.me` | Database GUI (DBGate) | Caddy reverse proxy |
| `s3.stackview.me` | Object storage dashboard | Caddy reverse proxy |
| `s3-api.stackview.me` | S3-compatible API endpoint | Caddy reverse proxy |

**Namecheap Configuration**: The DNS records for `stackview.me` are configured in Namecheap's control panel to point the root domain and wildcard (`*.stackview.me`) A records to the DigitalOcean Droplet's public IP address.

---

## 2. Containerization & Orchestration

### 2.1 Docker Compose Architecture

The application is organized into four primary compose files, each handling a specific responsibility layer:

#### **app-compose.yml** — Application Services

```
Services:
  - app: Main API backend (Go application)
  - migrate: Database schema migration runner
  - sqlc: SQL code generation service
  - redis: In-memory cache for sessions and real-time data
```

**Responsibilities:**
- Compiles and runs the Go API server on port 8000
- Executes database migrations before service startup
- Generates type-safe database access code from SQL queries
- Provides distributed caching and session management

**Dependency Graph:**
```
app depends_on: [sqlc (started), migrate (completed)]
  └─ Ensures code generation and schema are ready before app runs
```

#### **db-compose.yml** — Data & Storage Services

```
Services:
  - postgres: Relational database (PostgreSQL 17)
  - minio: S3-compatible object storage
  - dbgate: Web-based database GUI
```

**Responsibilities:**
- PostgreSQL handles all transactional data with persistent volume mounts (`/.volumes/postgres`)
- MinIO provides S3-compatible API for file uploads, stored in `/.volumes/minio`
- DBGate provides a web interface for manual database inspection and queries (port 3000 internally, routed via `db.stackview.me`)

#### **auth-compose.yml** — Identity & Access Management

```
Services:
  - keycloak: OAuth2/OIDC identity provider (v25.0)
```

**Responsibilities:**
- Manages user authentication, authorization, and token lifecycle
- Provides OAuth2/OIDC endpoints for third-party integrations
- Stores authentication data in PostgreSQL using a dedicated schema (`auth`)
- Exposed at `auth.stackview.me` for client authentication flows

#### **proxy-compose.yml** — Reverse Proxy & SSL/TLS

```
Services:
  - caddy: HTTP/2 reverse proxy with automatic SSL/TLS
```

**Responsibilities:**
- Acts as the single entry point for all HTTP/HTTPS traffic (ports 80, 443)
- Terminates SSL/TLS connections and manages certificate lifecycle (automatic with Let's Encrypt)
- Routes requests to appropriate backend services based on hostname
- Enforces HTTPS redirects for security

### 2.2 Networking Model

All services communicate over a shared custom Docker network (`mynet`):

```yaml
networks:
  mynet:
    external: true
```

**Network Topology:**
- Caddy listens on ports 80/443 (public internet)
- All backend services expose ports only on the Docker network
- Database ports are bound to `127.0.0.1` for host-only access (not accessible from the network)
- Service-to-service communication occurs via internal DNS (`service_name:port`)

**Example routing path:**
```
Client (HTTPS) 
  → Caddy (ports 80/443)
  → app:8000 (internal Docker network)
  → postgres:5432 (internal to app service)
```

### 2.3 Volume Management

Persistent data is stored in host volumes:

| Volume | Service | Path | Purpose |
|---|---|---|---|
| `postgres` | PostgreSQL | `/.volumes/postgres` | Relational database files |
| `minio` | MinIO | `/.volumes/minio` | Object storage files |
| `caddy_data` | Caddy | Named volume | SSL/TLS certificates and metadata |
| `caddy_config` | Caddy | Named volume | Caddy configuration state |

---

## 3. Reverse Proxy Configuration

### 3.1 Caddyfile Routing

The Caddyfile defines hostname-based routing rules that map public domains to internal services:

```
api.stackview.me {
    reverse_proxy app:8000
}

auth.stackview.me {
    reverse_proxy keycloak:8080
}

db.stackview.me {
    reverse_proxy dbgate:3000
}

s3.stackview.me {
    reverse_proxy minio:9001
}

s3-api.stackview.me {
    reverse_proxy minio:9000
}

stackview.me {
    reverse_proxy devstack-front:3000
}
```

**Key features:**
- **Automatic HTTPS**: Caddy automatically obtains and renews SSL certificates from Let's Encrypt
- **HTTP/2 Support**: All connections use HTTP/2 for improved performance
- **Service Discovery**: Internal Docker DNS resolves service names to their network IPs
- **Health-aware**: Backend services must be running for requests to succeed

---

## 4. Application Containerization

### 4.1 Multi-stage Go Build

The application uses a multi-stage Docker build to optimize image size and security:

```dockerfile
# Stage 1: Builder
FROM golang:1.25-alpine AS builder
  - Compiles Go source code with dependencies
  - Produces binary in /app/bin/main
  - Uses Alpine for smaller intermediate image

# Stage 2: Runtime
FROM alpine:latest
  - Contains only the compiled binary
  - Creates unprivileged 'backend' user
  - Final image size: ~20-50 MB (vs 500+ MB with full Go image)
```

**Security considerations:**
- Runs as non-root user (`backend`)
- Only production binary is in the final image
- No build tools or source code included in runtime image

---

## 5. Continuous Integration & Deployment

### 5.1 GitHub Actions Workflow

The CD pipeline is defined in `.github/workflows/main.yml` and executes on every push to `main` branch:

```yaml
Trigger: git push to main branch

Jobs:
  1. Checkout Code
     - Retrieves latest source from repository
  
  2. Create .env File
     - Injects secrets from GitHub Actions secrets store
     - Secrets include database credentials, API keys, etc.
  
  3. Generate SQLC Code
     - Runs sqlc code generation in Docker
     - Creates type-safe database access code
     - Ensures generated code is up-to-date
  
  4. Deploy App
     - Builds application image: docker compose -f app-compose.yml up -d --build
     - Updates running services with new code
     - Prunes old Docker images to save disk space
```

### 5.2 GitHub Actions Runner Configuration

The workflow runs on a **self-hosted runner** deployed on the DigitalOcean Droplet:

```yaml
runs-on: [self-hosted, backend]
```

**Architecture:**
- GitHub Actions runner daemon runs on the Droplet
- Workflow jobs execute directly on the Droplet host
- No external CI/CD infrastructure (no managed GitHub Actions runners)
- Direct access to Docker daemon for container operations

**Benefits:**
- Faster deployment (local execution, no external latency)
- Full control over environment and dependencies
- Cost reduction (no GitHub Actions compute charges)
- Direct file system access for image pruning and cleanup

---

## 6. Service Interdependencies

### 6.1 Startup Ordering

Services must start in a specific order to ensure healthy operations:

```
1. postgres (must be ready first)
   └─ Stores data for all services
   
2. redis (stateless, can start anytime)
   
3. minio (stateless, stores files)
   
4. migrate (runs once)
   └─ Creates/updates database schema
   └─ Depends on postgres being ready
   
5. sqlc (runs once)
   └─ Generates code, depends on nothing
   
6. app (depends on migrate + sqlc)
   └─ Connects to postgres, redis, minio
   
7. keycloak (depends on postgres)
   └─ Uses auth schema in same database
   
8. dbgate (optional, diagnostic tool)
   
9. caddy (depends on all backends)
   └─ Routes traffic to all services
```

### 6.2 Health Checks

Critical services include health checks:

```yaml
keycloak:
  healthcheck:
    test: ["CMD", "curl", "-f", "http://localhost:8080/health/live"]
    interval: 30s
    timeout: 10s
    retries: 3
```

Docker restarts services that fail health checks automatically.

---

## 7. Data Persistence & Backup

### 7.1 Database Strategy

- **PostgreSQL 17**: Stores all application data (tasks, users, organizations, etc.)
- **Replication**: Uses default PostgreSQL configuration (single instance)
- **Backups**: Should be implemented via scheduled `pg_dump` to external storage (recommended: DigitalOcean Spaces)

### 7.2 File Storage

- **MinIO Object Storage**: Provides S3-compatible API for application file uploads
- **Data Location**: Persistent volume `/.volumes/minio`
- **Access**: Available at `s3-api.stackview.me` for API clients and `s3.stackview.me` for dashboard

---

## 8. Environment Configuration

### 8.1 Environment Variables

All services share environment configuration via `.env` file:

```bash
# Database Configuration
DB_NAME=taskmanager
DB_USERNAME=postgres
DB_PASSWORD=<secure-password>
DB_PORT=5432
DB_HOST=postgres

# Redis
REDIS_HOST=redis

# MinIO
MINIO_ENDPOINT=minio:9000
MINIO_PUBLIC_ENDPOINT=<external-ip>:9000

# Keycloak
KEYCLOAK_ADMIN_USERNAME=admin
KEYCLOAK_ADMIN_PASSWORD=<secure-password>
KEYCLOAK_PORT=8080

# Time Zone
TZ=UTC
```

### 8.2 Secrets Management

Sensitive values are:
1. **Stored in `.env`** (on host, not in version control)
2. **Injected via GitHub Actions Secrets** during deployment
3. **Created at runtime** in the CD pipeline

---

## 9. Development Workflow

### 9.1 Local Development

```bash
# Setup network
docker network create mynet

# Start databases
docker compose -f db-compose.yml up -d

# Start auth service
docker compose -f auth-compose.yml up -d

# Start application (runs migrations automatically)
docker compose -f app-compose.yml up

# Start reverse proxy
docker compose -f proxy-compose.yml up -d
```

### 9.2 Production Deployment

```bash
# Automated via GitHub Actions
git push main
# → Workflow triggers on Droplet
# → Generates code, builds, deploys

# Manual commands (if needed)
docker compose -f app-compose.yml pull
docker compose -f app-compose.yml up -d --build
docker image prune -f  # cleanup
```

---

## 10. Key Architectural Decisions

| Decision | Rationale |
|----------|-----------|
| **Docker Compose (not Kubernetes)** | Simpler for single-server deployment, easier operational complexity, sufficient for application scale |
| **Self-hosted GitHub Actions** | Faster CI/CD, cost savings, full control, direct Droplet access |
| **Caddy as Reverse Proxy** | Automatic SSL/TLS, simple configuration, HTTP/2 support, minimal memory footprint |
| **Multi-stage Docker builds** | Smaller production images, security isolation, faster deployments |
| **DigitalOcean Droplet** | Predictable costs, simple management, built-in networking, good for monolithic architecture |
| **PostgreSQL + MinIO + Redis** | Industry-standard combination, mature tooling, excellent Go library support |

---

## 11. Monitoring & Observability

### 11.1 Current Capabilities

- **Container Logs**: Via `docker compose logs -f <service>`
- **Database GUI**: `db.stackview.me` (DBGate)
- **S3 Dashboard**: `s3.stackview.me` (MinIO console)
- **Keycloak Admin Console**: `auth.stackview.me/admin`

### 11.2 Recommended Additions

- Structured logging (JSON format to stdout)
- Centralized log aggregation (ELK stack or similar)
- Metrics collection (Prometheus)
- Application performance monitoring (APM)
- Uptime monitoring and alerting

---

## 12. Security Considerations

| Aspect | Implementation |
|--------|---|
| **Network Isolation** | Services only expose ports on Docker network; only Caddy listens on public ports |
| **SSL/TLS** | Automatic certificates via Let's Encrypt, enforced HTTPS |
| **Authentication** | Keycloak OAuth2/OIDC integration |
| **Database Access** | Bound to localhost only, no public exposure |
| **Container User** | Non-root user execution |
| **Secrets** | Environment-based, injected at runtime |

---

## Conclusion

The infrastructure implements a pragmatic, scalable architecture suitable for production deployment of the StackView task management system. By leveraging containerization, automated CI/CD, and industry-standard technologies, the system achieves reliability, maintainability, and operational simplicity while remaining cost-effective through DigitalOcean hosting and self-hosted deployment automation.
