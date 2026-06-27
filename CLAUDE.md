# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
make run            # Start server (auto-applies migrations on startup)
make test           # go test ./... -count=1
make fmt            # gofmt -s
make lint           # golangci-lint run (pinned v2.12.2)
make lint-fix       # Auto-fix lint issues
make vet            # go vet
make build          # Builds ./bin/server
make sqlc           # Regenerate internal/db/sqlc from queries (pinned sqlc v1.31.1)
make seed           # Loads 1001 users + 1.3M notifications (destructive: TRUNCATEs first)
make up / make down # Docker Compose lifecycle (Postgres + API)
```

Generated sqlc code is committed, so `go build` works without sqlc installed. After
changing `internal/db/migrations/*.sql` or `internal/db/queries/*.sql`, run `make sqlc`.

Run a single test:
```bash
go test ./internal/notification/... -run TestCreateAndGet -count=1
```

Migration commands:
```bash
make migrate-up
make migrate-down
make migrate-create name=<migration_name>
make migrate-force version=N   # recover dirty migration state
```

## Environment Variables

| Variable | Default | Notes |
|---|---|---|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable` | |
| `HTTP_ADDR` | `:8080` | |
| `JWT_SECRET` | `dev-secret-change-me` | Change in production |

## Architecture

This is a notifications REST API with JWT auth, built on Gin + PostgreSQL (pgx/v5, sqlc).

**Request flow:** HTTP → Gin router → `auth.RequireUser` middleware (protected routes) → Handler → Service → Repository → sqlc `Queries` → PostgreSQL

Each domain package (`user`, `notification`) is a vertical slice with three layers wired by constructors (DI), no global DB handle:

- **handler** — HTTP only: bind/validate input, call the service, map domain errors to status codes via the `httpx` envelope.
- **service** — business logic: password hashing, credential checks, token issuance (`user`); default status, ownership (`notification`).
- **repository** — thin adapter over the sqlc-generated `*Queries`; maps sqlc rows → domain models and `pgx.ErrNoRows` → `ErrNotFound`, unique violation (`23505`) → `ErrUsernameTaken`. Constructors take `sqlc.DBTX`, satisfied by `*pgxpool.Pool`, a `pgx.Tx`, or pgxmock.

**Packages:**

- `cmd/server` — Entry point: env config, migrate, open pool, wire router (`newRouter`), HTTP server with graceful shutdown
- `cmd/seed` — Runs migrations then executes embedded `seed.sql` (1000 random users + a fixed `kate`, 1.3M notifications)
- `internal/auth` — `TokenManager` (HS256 JWT, 24h TTL, subject=userID) + `RequireUser` middleware
- `internal/httpx` — Response envelope: `OK`/`Error` always emit `{status, data}` or `{status, errorMessage, data}`; `Pagination`
- `internal/user`, `internal/notification` — handler/service/repository slices (see above)
- `internal/db` — pgx pool with 30s retry; `golang-migrate` (pgx/v5 driver) over embedded `migrations/`; `RunInTx` transaction helper
- `internal/db/sqlc` — generated query layer (DO NOT EDIT); `internal/db/queries` — the `.sql` source

**Database (sqlc) & transactions:** SQL lives in `internal/db/queries/*.sql` (annotated `:one`/`:many`/`:execrows`), validated against the migrations at generate time. For atomic multi-step flows (e.g. bet + wallet debit), use `db.RunInTx(ctx, pool, func(tx pgx.Tx) error { ... })` and build tx-scoped repositories with `NewRepository(tx)` so they share one transaction.

**Auth middleware** is applied to a route group — all notification routes are protected, signup/login/healthz are public.

**Notification status** is an enum: `unread` | `read` | `archived`. Notification routes are user-scoped and `GET /notifications` supports `?limit&offset` (default 50/0, cap 100).

## Test Patterns

- **Repository tests** — use `pgxmock` against the sqlc-generated queries; `newTestRepo(t)` → `NewRepository(mock)`, register `ExpectQuery`/`ExpectExec`, verify with `mock.ExpectationsWereMet()`. Match sqlc arg types (e.g. `status` as `string`, `limit/offset` as `int32`).
- **Service tests** — business logic (bcrypt hashing/verification, default status) against in-memory fake repositories.
- **Handler tests** — `httptest` with in-memory fake services (no DB); `gin.SetMode(gin.TestMode)` in `init()`; a `do(...)` helper injects a valid bearer token; decode the `httpx` envelope (`data` block) when asserting bodies.
- **Auth tests** — token round-trips, expiry, middleware 401 cases; `allowAll{}` stub for `Authenticator`.
- **Tx tests** — `RunInTx` commit/rollback via pgxmock `ExpectBegin`/`ExpectCommit`/`ExpectRollback`.

## Key Dependencies

- `github.com/gin-gonic/gin` v1.12.0
- `github.com/golang-jwt/jwt/v5` v5.3.1
- `github.com/jackc/pgx/v5` — Postgres driver + pool
- `github.com/golang-migrate/migrate/v4` v4.19.1 (pgx/v5 driver)
- sqlc v1.31.1 — generates `internal/db/sqlc` (tool, not a module dependency)
- `golang.org/x/crypto` — bcrypt
- `github.com/pashagolub/pgxmock/v4` (test only)