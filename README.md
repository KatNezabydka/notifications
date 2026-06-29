# Notifications API

A CRUD REST API for user notifications, built with **Go** ([Gin](https://gin-gonic.com/)) and **PostgreSQL** accessed natively via [pgx/v5](https://github.com/jackc/pgx) (no `database/sql`/`lib/pq`). Users authenticate with **JWT bearer tokens**; every notification belongs to a user. Ships with tests, versioned migrations, a seed command, a multi-stage Docker build, `docker compose`, and a `Makefile`.

## Authentication

- `POST /signup` and `POST /login` are public. Both return a signed JWT plus the user record.
- Passwords are hashed with **bcrypt**; the hash is never returned.
- All `/notifications` routes require an `Authorization: Bearer <token>` header. A missing, malformed, expired, or unknown-user token returns `401`.
- Tokens are HS256, signed with `JWT_SECRET`, and expire after 24h.
- Notifications are **scoped to the authenticated user** — you only ever see, edit, or delete your own.

## Models

### User

| Field        | Type      | Notes                              |
|--------------|-----------|------------------------------------|
| `id`         | int64     | Auto-generated primary key         |
| `username`   | string    | Required, unique                   |
| `created_at` | timestamp | Set by the database (RFC 3339)     |

The password hash is stored but never serialized.

### Notification

| Field       | Type      | Notes                                                  |
|-------------|-----------|--------------------------------------------------------|
| `id`        | int64     | Auto-generated primary key                             |
| `text`      | string    | Required                                               |
| `status`    | string    | One of `unread`, `read`, `archived` (default `unread`) |
| `user_id`   | int64     | Owning user, taken from the auth token (FK → `users`)  |
| `timestamp` | timestamp | Set by the database on creation (RFC 3339)             |

## Project layout

```
.
├── cmd/
│   ├── server/                   # API entrypoint: config, DB connect, migrate, router, HTTP server
│   ├── seed/                     # DB seeding command (seed.sql + main.go)
│   └── sync/                     # notification status rotation (concurrent worker pool)
├── internal/
│   ├── auth/                     # JWT token manager + bearer-token middleware
│   ├── httpx/                    # shared response envelope (status/data/errorMessage)
│   ├── db/
│   │   ├── db.go                 # pgx connection pool + migration runner (golang-migrate)
│   │   ├── tx.go                 # RunInTx transaction helper
│   │   ├── migrations/           # versioned .up.sql / .down.sql files (also sqlc's schema)
│   │   ├── queries/              # *.sql query source for sqlc
│   │   └── sqlc/                 # sqlc-generated query layer (DO NOT EDIT)
│   ├── notification/             # model / repository (sqlc) / service / handler (+ tests)
│   └── user/                     # model / repository (sqlc) / service / handler (+ tests)
├── sqlc.yaml                     # sqlc config (queries + schema → internal/db/sqlc)
├── .env / .env.example           # environment config (.env is gitignored)
├── Dockerfile                    # production image
├── Dockerfile-debug              # Delve debug image (remote debugging on :2345)
├── docker-compose.yml            # base stack (db + api)
├── docker-compose.debug.yml      # debug override (api under Delve)
├── Makefile
└── README.md
```

## Architecture

Each domain package is a vertical slice with three layers wired by constructors (dependency injection); there is no global database handle and `context.Context` flows through every call:

- **handler** — HTTP only: binds/validates input, calls the service, and writes the shared `httpx` envelope.
- **service** — business logic: password hashing, credential verification, and token issuance (`user`); default status and per-user ownership (`notification`).
- **repository** — a thin adapter over the [sqlc](https://sqlc.dev)-generated `*Queries`; maps generated rows → domain models and `pgx.ErrNoRows` → `ErrNotFound`, unique violations (`23505`) → `ErrUsernameTaken`. Constructors take `sqlc.DBTX`, satisfied by `*pgxpool.Pool`, a `pgx.Tx`, or pgxmock.

### Response envelope

Every JSON endpoint answers in one of two shapes:

```jsonc
{ "status": "ok",    "data": { /* ... */ } }
{ "status": "error", "errorMessage": "…", "data": {} }
```

List endpoints embed paging in `data`, e.g. `GET /notifications` → `data: { notifications: [...], pagination: { limit, offset } }` (`?limit&offset`, default 50/0, cap 100).

### Database queries (sqlc)

SQL is **not** hand-scanned. Queries live in `internal/db/queries/*.sql` (annotated `-- name: X :one|:many|:execrows`) and sqlc generates a type-safe layer in `internal/db/sqlc`, validated against the migrations as its schema. Generated code is committed, so `go build` works without sqlc installed.

To add or change a query:

1. Edit/add a migration in `internal/db/migrations` if the schema changes.
2. Edit `internal/db/queries/*.sql`.
3. Run `make sqlc` to regenerate.
4. Call the new method from a repository, mapping the row to a domain model.

### Transactions

For atomic multi-step flows (e.g. placing a bet and debiting a wallet), wrap the work in `db.RunInTx` and build tx-scoped repositories from the provided `pgx.Tx` — they then share one transaction that commits or rolls back together:

```go
err := db.RunInTx(ctx, pool, func(tx pgx.Tx) error {
    notifs  := notification.NewRepository(tx)
    wallets := wallet.NewRepository(tx)
    // ... use both; any returned error rolls everything back
    return nil
})
```

## API endpoints

| Method | Path                  | Auth | Description                  | Success |
|--------|-----------------------|------|------------------------------|---------|
| POST   | `/signup`             | no   | Create an account, get token | 201     |
| POST   | `/login`              | no   | Authenticate, get token      | 200     |
| GET    | `/healthz`            | no   | Health check                 | 200     |
| POST   | `/notifications`      | yes  | Create a notification        | 201     |
| GET    | `/notifications`      | yes  | List your notifications      | 200     |
| GET    | `/notifications/{id}` | yes  | Get one of your notifications| 200     |
| PUT    | `/notifications/{id}` | yes  | Update a notification         | 200     |
| DELETE | `/notifications/{id}` | yes  | Delete a notification         | 204     |

Request/response bodies are JSON. Errors return `{"error": "..."}`. Signup/login respond with `{"token": "...", "user": {...}}`.

## Configuration

The server is configured via environment variables:

| Variable       | Default                                                                     |
|----------------|-----------------------------------------------------------------------------|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable` |
| `HTTP_ADDR`    | `:8080`                                                                     |
| `JWT_SECRET`   | `dev-secret-change-me` — **set a strong value in production**               |

## Migrations

The schema lives in versioned files under `internal/db/migrations` (`{version}_{name}.up.sql` / `.down.sql`), embedded into the binary and applied with [golang-migrate](https://github.com/golang-migrate/migrate). Pending **up** migrations run automatically on server startup, so `make run` keeps the schema current.

For manual control (rollbacks, scaffolding, inspecting state) use the Make targets, which install a pinned `migrate` CLI on first use:

```bash
make migrate-up                      # apply all pending up migrations
make migrate-down                    # roll back the most recent migration
make migrate-create name=add_foo     # scaffold a new migration pair
make migrate-version                 # print the current schema version
make migrate-force version=1         # force version (recover a dirty state)
```

All migration targets honour `DATABASE_URL` and can be overridden, e.g. `make migrate-up DATABASE_URL=postgres://...`.

## Seeding

`make seed` (or `go run ./cmd/seed`) loads sample data (~2 min):

- **1,000,000 users**, each with the password `password`. The bcrypt hash is computed once and reused across all rows (hashing a million rows individually would take hours), so seeded accounts can still log in.
- A fixed **`kate`** account (password `testpassword`) with an exact split of 100,000 unread + 100,000 read + 100,000 archived notifications — a stable target for manual testing.
- **10,000,000 notifications**, spread unevenly across the generated users (a long-tailed distribution — low user ids own far more rows than high ones).

The seed runs migrations first, then `TRUNCATE`s and reloads, so it is idempotent and safe to re-run. **It destroys existing data.**

## Notification status sync

`make sync` (or `go run ./cmd/sync`) advances every user's notifications one step — `unread → read → archived → unread` — using a single `CASE` update per batch (the rotation is applied exactly once per row). A producer walks the users table with keyset pagination and feeds id batches to a pool of worker goroutines that rotate them concurrently; batches are disjoint by `user_id`, so no row is touched twice and the per-batch `UPDATE`s never lock the same rows.

```bash
make sync                              # rotate for real
make sync-dry                          # read-only preview (no writes)
go run ./cmd/sync --dry-run            # same as sync-dry
go run ./cmd/sync --batch-size 5000    # users per batch (default 2000)
go run ./cmd/sync --workers 8          # concurrent workers (default 8; keep <= DB pool size, 10)
```

`--dry-run` reports how many notifications would change and the projected status breakdown without writing anything:

```
[dry-run] 1000001 users, 10300000 notifications would be rotated (5.032s, 8 workers)
[dry-run] current:   unread=3431007 read=3434643 archived=3434350
[dry-run] projected: unread=3434350 read=3431007 archived=3434643
```

## Run with Docker (recommended)

Brings up Postgres and the API together:

```bash
make up        # docker compose up --build -d
make logs      # tail API logs
make down      # stop everything
```

The API is then available at `http://localhost:8080`.

## Run locally

Requires a reachable Postgres. Quickest way to get one:

```bash
docker compose up -d db
make run       # go run ./cmd/server (auto-applies migrations)
make seed      # optional: load sample data
```

## Make targets

```bash
make help            # list all targets
make build           # build ./bin/server
make run             # run the server (auto-migrates on startup)
make seed            # load sample data: 1M users + 10M notifications (TRUNCATEs first)
make sync            # rotate notification statuses (unread->read->archived->unread)
make sync-dry        # preview the rotation without writing (read-only)
make sqlc            # regenerate internal/db/sqlc from queries (auto-installs pinned sqlc)
make migrate-up      # apply pending up migrations
make migrate-down    # roll back the most recent migration
make migrate-create  # scaffold a migration (name=...)
make migrate-version # print current schema version
make migrate-force   # force schema version (version=...)
make test            # run all tests
make vet             # go vet
make fmt             # gofmt -s
make lint            # run golangci-lint (auto-installs pinned version)
make lint-fix        # run golangci-lint with autofix
make docker-build    # build the Docker image
make up / down       # docker compose lifecycle
```

## Code style & static analysis

Formatting and linting standards are enforced by tooling, not convention:

- **`.editorconfig`** — baseline whitespace rules (tabs for Go, 2-space for YAML/JSON/Markdown, final newline, trimmed trailing whitespace).
- **`gofmt -s`** — canonical Go formatting. Run `make fmt` before committing.
- **[golangci-lint](https://golangci-lint.run/)** — configured in `.golangci.yml`, pinned to a known version in the `Makefile` so results are reproducible. Enabled analyzers include `staticcheck`, `govet`, `errcheck`, `gosec`, `revive`, `gocritic`, `errorlint`, `bodyclose`, `goimports`, and `misspell`.

```bash
make lint       # check (installs the pinned golangci-lint on first run)
make lint-fix   # apply autofixes where supported
```

Imports are grouped with the `notifications-api` module as a local prefix. Test files relax a few security/error-check rules (see the `issues.exclude-rules` block in `.golangci.yml`).

## Testing

```bash
make test
```

- **Repository tests** use [`pgxmock`](https://github.com/pashagolub/pgxmock) against the sqlc-generated queries to verify SQL and error mapping (`pgx.ErrNoRows` → `ErrNotFound`, unique violation → `ErrUsernameTaken`) without a real database.
- **Service tests** cover business logic (bcrypt hashing/verification, login error mapping, default status) against in-memory fakes.
- **Handler tests** exercise routing, validation, and status codes against in-memory fakes via `httptest`, decoding the response envelope.
- **Auth tests** cover the JWT round-trip (sign/verify, wrong secret, expiry) and the middleware (missing/invalid token → 401), including the composed router wiring in `cmd/server`.
- **Transaction tests** verify `db.RunInTx` commit/rollback via pgxmock's `ExpectBegin`/`ExpectCommit`/`ExpectRollback`.

## Example requests

```bash
# Sign up (returns a token + user)
curl -s -X POST localhost:8080/signup \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"password"}'

# Log in and capture the token
TOKEN=$(curl -s -X POST localhost:8080/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"password"}' | jq -r .token)

# Create a notification (auth required; user is taken from the token)
curl -s -X POST localhost:8080/notifications \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"text":"Welcome!"}'

# List your notifications
curl -s localhost:8080/notifications -H "Authorization: Bearer $TOKEN"

# Get one
curl -s localhost:8080/notifications/1 -H "Authorization: Bearer $TOKEN"

# Update
curl -s -X PUT localhost:8080/notifications/1 \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"text":"Welcome back!","status":"read"}'

# Delete
curl -s -X DELETE localhost:8080/notifications/1 \
  -H "Authorization: Bearer $TOKEN" -i
```
