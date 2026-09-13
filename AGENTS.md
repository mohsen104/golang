# AGENTS.md

Project-specific guidance for agents working in this repository. Document only what the codebase already does.

## Overview

`my-golang` (`github.com/yourorg/my-golang`) is a modular monolith HTTP API written in Go. It uses Gin, PostgreSQL (pgx), Redis, SQLC, JWT access tokens, opaque refresh/reset tokens, and permission-based RBAC.

There is no README; Taskfile + this file are the operational sources of truth.

## Architecture

Composition root lives in `internal/app`:

- `App` — shared infra (config, logger, Postgres, Redis, `TxManager`)
- `container` — wires module repos/services/handlers and mounts routes
- `NewRouter` — Gin engine + global middleware
- `Server` — HTTP listen / graceful shutdown

Feature code lives in `internal/modules/<name>`. Shared infra is in `internal/platform`. Reusable libraries with no app wiring are in `pkg`.

### Request flow

1. Global middleware (recovery → request ID → logger → secure headers → CORS → body limit → timeout → rate limit)
2. Unversioned health routes: `/health`, `/ready`, `/live`
3. Swagger at `/swagger/*` when not production
4. Versioned API under `/api/{APP_API_VERSION}` (default `v1`)
5. Module `RegisterRoutes` → handler (bind/validate) → service (use cases) → repository (SQLC via `database.Executor`)

### Module layout

Each feature package typically has:

| File | Responsibility |
|------|----------------|
| `model.go` | Domain entities (often embed `utils.BaseModel`) |
| `dto.go` | Request/response types + mappers |
| `validator.go` | `pkg/validator` wrappers |
| `repository.go` | Persistence interface + SQLC adapter |
| `service.go` | Business logic; maps repo errors → `AppError` |
| `handler.go` | HTTP only; no DB access |
| `routes.go` | Route registration |

Current modules: `auth`, `user`, `role`, `permission`, `role_permission`, `user_role`, `audit`, `province`. New modules are constructed and registered in `internal/app/container.go`.

### Layer rules

- **Handler**: bind JSON/query, validate, call service, write `pkg/response` envelope
- **Service**: use cases, hashing/tokens, transactions via `TxManager.WithinTx`
- **Repository**: SQLC only; return package sentinel errors (`ErrNotFound`, …); never return `AppError`
- **Platform**: shared infra/middleware/security — no feature business logic
- **pkg**: pure helpers used by multiple packages

## Database / SQLC

- Schema changes: numbered `migrations/*.up.sql` + `*.down.sql` (golang-migrate)
- Queries: `sql/queries/*.sql` → generate into `internal/platform/database/sqlc` (`task sqlc`)
- Do not hand-edit generated SQLC files
- Soft deletes via `deleted_at`; active-row queries filter `deleted_at IS NULL`
- Primary keys: UUID v7 from `utils.NewUUIDv7()`
- Repositories: `sqlc.New(database.Executor(ctx, pool))` so ambient transactions work

## Auth / authorization

- Access token: JWT Bearer (`Authorization: Bearer …`); middleware stores user id in `ContextKeyUserID`
- Refresh tokens: opaque random values; only SHA-256 hashes stored
- Auth public routes under `/auth/*`; self-service (`/me`, sessions, change-password) use `Authenticate` only
- `user`, `role`, `permission`, `role_permission`, `user_role`, `audit`, and `province` routes: `Authenticate` + `RequirePermission` with keys like `users.read`, `roles.assign_permission`, `audit_logs.read`, `provinces.read`
- Seeded permissions/role: migration `000008_seed_rbac` (`superuser` role; no user auto-assigned); `000010_seed_audit_permission` adds `audit_logs.read`
- Audit: append-only `audit_logs` table; services record via `audit.Recorder`; request meta (IP/UA/request ID/actor) attached with `audit.AttachMeta` after authenticate (public auth handlers call `audit.MetaFromGin` explicitly)

## Errors / responses / logging

- Client-safe errors: `pkg/errors.AppError` constructors
- HTTP envelope: `pkg/response` (`success`, `message`, `data`, `errors`)
- Unknown errors → 500 with generic message; wrap causes with `WithCause` / `NewInternalError` for logs only
- Logging: `log/slog` JSON via `pkg/logger`; HTTP middleware logs method/path/status/latency/request ids

## Configuration

- Loaded by Viper from env and optional `.env` (`internal/platform/config`)
- Copy `.env.example` → `.env` for local runs
- Required at startup: Postgres, Redis, JWT secret (and validation rules in `config.validate`)

## Testing

- Unit tests with `testify/require`
- Prefer external test packages (`auth_test`, `middleware_test`) and hand-written fakes implementing interfaces
- No generated mocks; no DB/Redis integration test suite in-repo today
- Coverage today: auth/role/user_role/audit services, JWT, auth/authorize middleware

## Naming conventions

- Packages: short, lowercase (`auth`, `user`, `role`, `permission`, `rolepermission`, `userrole`, `audit`)
- Constructors: `NewHandler`, `NewService`, `NewRepository`
- Repo sentinel errors: `ErrNotFound`, `ErrEmailAlreadyExists`, …
- Permission keys: `<resource>.<action>` (e.g. `users.create`, `audit_logs.read`)
- JSON/API fields: `snake_case`
- Identifiers in Go: exported where needed for tests/wiring; unexported service/repo structs

## Development rules

1. Preserve existing layering; do not introduce new frameworks or patterns not already used.
2. Wire new features only through `internal/app/container.go`.
3. After SQL or schema changes: migrate + `task sqlc`.
4. After handler/DTO/swagger comment changes: `task swagger`.
5. Do not commit `.env` or secrets.
6. Prefer extending current modules over adding parallel abstractions.

## Commands

```bash
task run              # go run ./cmd/api
task build            # binary to ./bin/my-golang
task fmt              # gofmt + gofumpt + goimports
task vet              # go vet ./...
task swagger          # swag init → ./docs
task sqlc             # sqlc generate
task migrate-up       # apply migrations
task migrate-down     # roll back one
task migrate-create NAME=...
task docker-up|docker-down|docker-build

go test ./...
golangci-lint run     # config: .golangci.yml
```

Default DB URL for migrate tasks: `postgres://postgres:postgres@localhost:5432/my_golang?sslmode=disable`.
