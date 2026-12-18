# ProjectSphere

Multi-tenant Team & Resource Management Platform.
Stack: Angular 18 • TypeScript • SCSS • Go 1.23 • Gin • Ent • PostgreSQL 16

## Prerequisites
- Docker + Docker Compose
- (Local dev) Go 1.23+, Node 20+, PostgreSQL 16

## Quick Start
```bash
docker compose up --build -d --wait
```
- Frontend: http://localhost:4200
- API: http://localhost:8080/api
- Swagger: http://localhost:8080/swagger/index.html
- Health: http://localhost:8080/api/health

For a fresh database, run `docker compose exec backend /server seed` once. Existing demo accounts can sign in after the upgrade.

## Demo Credentials
| Role | Email | Password |
|---|---|---|
| Super Admin | super@aurex.test | Password123! |
| Org Admin (Acme) | admin@acme.test | Password123! |
| Project Manager (Acme) | pm@acme.test | Password123! |
| Team Member (Acme) | dev@acme.test | Password123! |
| Org Admin (Globex) | admin@globex.test | Password123! |

## Environment Variables
See `backend/.env.example`. Required: `DATABASE_URL`, `JWT_SECRET`.

## Database Setup
On startup, the backend backfills the new tenant and timestamp columns on existing records, then runs Ent schema migration. Keep the existing Compose volumes when upgrading.

## Running Tests
```bash
cd backend && go generate ./internal/ent && go mod tidy && go test ./...
cd ../frontend && npm install && npm test
```

## Architecture
```mermaid
graph LR
  A[Angular SPA] -->|JWT Bearer| B[Gin API /api]
  B --> C[Middleware: Auth / RBAC / Tenant]
  C --> D[Handlers]
  D --> E[Services]
  E --> F[Repositories]
  F --> G[Ent ORM]
  G --> H[(PostgreSQL)]
  D --> I[Local Uploads]
```

## ER Diagram
```mermaid
erDiagram
  TENANT ||--o{ USER : has
  TENANT ||--o{ PROJECT : owns
  TENANT ||--o{ TASK : owns
  PROJECT ||--o{ TASK : contains
  PROJECT ||--o{ PROJECT_MEMBER : has
  USER ||--o{ PROJECT_MEMBER : joins
  TASK ||--o{ COMMENT : has
  TASK ||--o{ ATTACHMENT : has
  USER ||--o{ TASK : assigned
  USER ||--o{ NOTIFICATION : receives
  TENANT ||--o{ AUDIT_LOG : records
```

## Tenant Isolation
- `tenant_id` is embedded in the JWT and injected into `gin.Context` by `middleware.Auth`.
- Every tenant-owned Ent query is scoped with `TenantIDEQ(ctxTenantID)`.
- Cross-tenant access returns **404** (proven by `TestTenantIsolation_*`).
- Super Admin only hits `/api/admin/*`; no implicit access to tenant business records. Support access would require an explicit short-lived scoped token (documented as future work).

## Scope Notes / Future Work
- Notifications are poll-based.
- Migrations use Ent auto-migrate at startup.
- Support-access impersonation documented but not implemented.
- Password reset, email verification, MFA, billing out of scope.
