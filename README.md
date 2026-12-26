# Smart Commerce & Logistics Platform — Gin starter

A **modular monolith** starter: one Go API, one PostgreSQL database, Redis available for future caching/background jobs, and a React + TypeScript frontend to add later.

## Included
- Gin router with `/health`, `/ready` and `/api/v1/`
- PostgreSQL connection pool using `pgx`
- Environment-based configuration and JSON logging (`slog`)
- Graceful HTTP shutdown
- Docker Compose for PostgreSQL and Redis
- Domain module placeholders

## Requirements
- Go 1.24+
- Docker Desktop

## Start locally
```bash
cp .env.example .env
docker compose up -d postgres redis
set -a
source .env
set +a
go mod tidy
go run ./cmd/server
```
Try:
```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
curl http://localhost:8080/api/v1/
```

## Module path
`github.com/yourusername/smart-commerce-logistics` is a placeholder. Replace it consistently in `go.mod` and imports when you create your own repository. It can remain unchanged for local learning.

## Suggested module structure as modules grow
```text
internal/modules/<module>/
  domain/           # entities, value objects, business rules
  application/      # use cases and orchestration
  infrastructure/   # database/repository implementations
  transport/http/   # Gin handlers and HTTP DTOs
```
Keep Gin out of `domain` and `application`, so business logic can be tested without an HTTP server.

## Suggested implementation order
1. Identity
2. Customer
3. Catalog
4. Commerce
5. Inventory
6. Warehouse, fleet, logistics and tracking
7. Notifications and reporting

## Architecture guidelines
- Keep this as a modular monolith; avoid premature microservices.
- Each module owns its tables and business rules.
- Other modules should call application interfaces rather than directly updating another module's tables.
- Use transactions for atomic workflows and add database migrations before business tables.

## Notes
Redis is started but not yet connected to the application. Authentication, migrations, OpenAPI, tests, metrics and tracing are intentionally left for the next implementation steps. This is a learning starter, not production-ready; add secrets management, TLS, rate limiting, request IDs, migrations and monitoring before production use.
