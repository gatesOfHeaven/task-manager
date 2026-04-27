# Infrastructure & Deployment Methodology

## Abstract

This section describes the infrastructure architecture and deployment methodology employed for the StackView Task Manager application. The system utilizes containerized microservices orchestrated through Docker Compose, deployed on a DigitalOcean virtual machine, with domain routing managed through Caddy reverse proxy and DNS configuration via Namecheap.

---

## Infrastructure Architecture

### Hosting & Domain Configuration

The application is deployed on a single DigitalOcean Droplet virtual machine. Domain management is configured through Namecheap, where the root domain `stackview.me` and wildcard subdomain `*.stackview.me` A records are configured to point to the Droplet's public IP address. This configuration enables DNS resolution of service-specific subdomains (e.g., `api.stackview.me`, `auth.stackview.me`) directly to the hosting infrastructure.

### Service Architecture

The deployment comprises four logically separated compose configurations:

1. **Application Services** (`app-compose.yml`): Contains the Go API backend, Redis cache, database migrations, and SQL code generation services
2. **Data Services** (`db-compose.yml`): PostgreSQL 17 relational database, MinIO S3-compatible object storage, and DBGate database GUI
3. **Authentication Services** (`auth-compose.yml`): Keycloak OAuth2/OIDC identity provider
4. **Proxy Services** (`proxy-compose.yml`): Caddy HTTP/2 reverse proxy with automatic SSL/TLS certificate management

All services communicate over a custom Docker network (`mynet`), enabling service-to-service communication via internal DNS resolution. Persistent data is maintained through host-mounted volumes for PostgreSQL and MinIO, while Caddy stores SSL certificates in named volumes.

### Reverse Proxy Configuration

The Caddy reverse proxy implements hostname-based routing that maps public domains to internal services:

| Public Domain | Internal Service | Port |
|---|---|---|
| api.stackview.me | app | 8000 |
| auth.stackview.me | keycloak | 8080 |
| db.stackview.me | dbgate | 3000 |
| s3.stackview.me | minio (console) | 9001 |
| s3-api.stackview.me | minio (API) | 9000 |

Caddy automatically negotiates and maintains SSL/TLS certificates through Let's Encrypt, eliminating manual certificate management. All traffic is encrypted via HTTPS/2 and transparently proxied to corresponding backend services.

---

## Application Containerization

The Go backend application is containerized using a two-stage Docker build strategy:

**Builder Stage**: Compiles Go source code in a `golang:1.25-alpine` container, producing a single executable binary and resolving all dependencies.

**Runtime Stage**: Deploys only the compiled binary in a minimal `alpine:latest` container running as a non-root user (`backend`), reducing the final image size to approximately 20-50 MB.

This approach provides security isolation by excluding build tools and source code from production images while minimizing deployment overhead.

---

## Continuous Integration & Deployment

Deployment is automated through a GitHub Actions workflow that triggers on every push to the main branch. The workflow executes on a self-hosted runner deployed directly on the DigitalOcean Droplet, enabling local code generation, container builds, and service updates without external CI infrastructure.

The deployment pipeline consists of:

1. **Code Checkout**: Retrieves latest source from the repository
2. **Secret Injection**: Injects environment variables from GitHub Actions secrets store
3. **Code Generation**: Executes sqlc to generate type-safe database access code from SQL queries
4. **Service Deployment**: Builds and deploys containers via Docker Compose with `--build` flag
5. **Cleanup**: Removes unused Docker images to manage disk space

This self-hosted approach reduces deployment latency and eliminates GitHub Actions compute costs while maintaining full deployment automation.

---

## Dependency Management & Startup Ordering

Services are initialized according to a strict dependency graph to ensure operational readiness:

```
PostgreSQL (primary dependency)
├── Migrations (schema initialization)
├── Keycloak (authentication)
└── Application
    ├── Redis (caching)
    └── MinIO (file storage)
    
Caddy (depends on all services ready)
```

The application compose file enforces startup ordering through dependency conditions:

```yaml
app:
  depends_on:
    sqlc:
      condition: service_started
    migrate:
      condition: service_completed_successfully
```

This ensures database schema migrations complete before the application service starts, preventing data consistency issues.

---

## Data Persistence & Security

### Database Strategy

PostgreSQL 17 serves as the primary relational database, storing all application state (users, organizations, tasks, etc.). Data is persisted to a host-mounted volume (`/.volumes/postgres`) to survive container restarts.

### Object Storage

MinIO provides S3-compatible object storage for file uploads and attachments, with data persisted in `/.volumes/minio`. The application accesses MinIO through internal DNS (`minio:9000`) while external clients access the S3-compatible API endpoint at `s3-api.stackview.me`.

### Security Isolation

- Database ports are bound exclusively to `127.0.0.1` (host-local only)
- Backend services communicate via internal Docker network
- Public traffic flows solely through Caddy reverse proxy
- All connections are encrypted via HTTPS/2
- Container execution uses non-root user privileges

---

## Environment Configuration & Secrets

All services consume configuration from a unified `.env` file containing:

- Database connection parameters (host, port, credentials)
- Service endpoints (Redis, MinIO, Keycloak)
- Authentication credentials (Keycloak admin)
- Timezone configuration

Sensitive values are stored in GitHub Actions secrets and injected at deployment time via the CD pipeline, preventing hardcoding of credentials in version control.

---

## Key Design Decisions & Rationale

| Component | Choice | Justification |
|---|---|---|
| **Orchestration** | Docker Compose | Sufficient for single-server deployment; simpler operational model than Kubernetes |
| **CI/CD** | Self-hosted GitHub Actions | Local execution reduces latency; eliminates managed runner costs; direct infrastructure access |
| **Reverse Proxy** | Caddy | Automatic SSL/TLS, minimal configuration, HTTP/2 support, low memory footprint |
| **Database** | PostgreSQL 17 | Mature ACID compliance, excellent Go integration, proven scalability |
| **Object Storage** | MinIO | S3-compatible API, simplifies client code, enables local testing |
| **Hosting** | DigitalOcean | Predictable costs, simple management, sufficient for monolithic architecture |
| **Build Strategy** | Multi-stage Docker | Reduces image size, improves security, speeds deployment |

---

## Monitoring & Observability

The infrastructure provides basic operational visibility through:

- Container logs accessible via Docker CLI
- Database GUI interface (DBGate) at `db.stackview.me`
- MinIO dashboard at `s3.stackview.me`
- Keycloak admin console at `auth.stackview.me/admin`

For production enhancement, structured logging and centralized metrics collection are recommended future additions.

---

## Conclusion

The described infrastructure employs industry-standard containerization and deployment practices to provide a reliable, scalable, and maintainable platform for the StackView Task Manager application. The architecture balances operational simplicity (Docker Compose on single Droplet) with production-grade features (automatic SSL/TLS, automated CI/CD, service isolation, health monitoring) while maintaining cost efficiency through self-hosted deployment automation.
