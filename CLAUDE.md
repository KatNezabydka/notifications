# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
make run            # Start server (auto-applies migrations on startup)
make test           # go test ./... -count=1
make fmt            # gofmt -s
make lint           # golangci-lint run (pinned v1.62.2)
make lint-fix       # Auto-fix lint issues
make vet            # go vet
make build          # Builds ./bin/server
make seed           # Loads 1000 users + 1M notifications (destructive: TRUNCATEs first)
make up / make down # Docker Compose lifecycle (Postgres + API)
```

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

This is a notifications REST API with JWT auth, built on Gin + PostgreSQL.

**Request flow:** HTTP → Gin router → `auth.RequireUser` middleware (protected routes) → Handler → Store → PostgreSQL

**Packages:**

- `cmd/server` — Entry point: reads env config, opens DB pool, runs migrations, wires router, starts HTTP server with graceful shutdown (SIGINT/SIGTERM)
- `cmd/seed` — Standalone command: runs migrations then executes embedded `seed.sql` (1000 users, 1M notifications)
- `internal/auth` — `TokenManager` (HS256 JWT, 24h TTL, subject=userID) + `RequireUser` gin middleware that validates bearer token, checks user still exists, stores user ID in context
- `internal/user` — Signup/login handlers; bcrypt password hashing; `Store` maps `pq` unique-violation errors to `ErrUsernameTaken`
- `internal/notification` — Full CRUD; all DB operations are scoped to `user_id` (ownership enforced at SQL level with `AND user_id = $N`)
- `internal/db` — PostgreSQL connection pool with 30s retry, `golang-migrate` runner using embedded `migrations/` FS

**Auth middleware** is applied to a route group — all notification routes are protected, signup/login/healthz are public.

**Notification status** is an enum: `unread` | `read` | `archived`.

## Test Patterns

Three tiers:

1. **Store tests** (`*_test.go` in each package) — use `go-sqlmock`; set up with `newTestStore(t)`, register `ExpectQuery`/`ExpectExec`, verify with `mock.ExpectationsWereMet()`
2. **Handler tests** — use `httptest` with in-memory fake service structs (no DB); `gin.SetMode(gin.TestMode)` in `init()`; a `do(t, router, method, path, body)` helper injects a valid bearer token
3. **Auth tests** — token round-trips, expiry, middleware 401 cases; use `allowAll{}` stub for the `Authenticator` interface

## Key Dependencies

- `github.com/gin-gonic/gin` v1.12.0
- `github.com/golang-jwt/jwt/v5` v5.3.1
- `github.com/lib/pq` v1.10.9
- `github.com/golang-migrate/migrate/v4` v4.19.1
- `golang.org/x/crypto` — bcrypt
- `github.com/DATA-DOG/go-sqlmock` v1.5.2 (test only)