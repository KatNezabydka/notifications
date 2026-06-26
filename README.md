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
│   ├── server/main.go            # entrypoint: config, DB connect, migrate, router, HTTP server
│   └── seed/                     # DB seeding command (seed.sql + main.go)
├── internal/
│   ├── auth/                     # JWT token manager + bearer-token middleware
│   ├── db/
│   │   ├── db.go                 # pgx connection pool + migration runner (golang-migrate) + DBTX
│   │   └── migrations/           # versioned .up.sql / .down.sql files
│   ├── notification/             # model / repository (pgx) / service / handler (+ tests)
│   └── user/                     # model / repository (pgx) / service / handler (+ tests)
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── README.md
```

## Architecture

Each domain package is a vertical slice with three layers wired by constructors (dependency injection); there is no global database handle and `context.Context` flows through every call:

- **handler** — HTTP only: binds/validates input, calls the service, maps domain errors to status codes.
- **service** — business logic: password hashing, credential verification, and token issuance (`user`); default status and per-user ownership (`notification`).
- **repository** — data access over a `*pgxpool.Pool` (behind a small `db.DBTX` interface) using pgx's `CollectRows` / `RowToStructByName`; maps `pgx.ErrNoRows` → `ErrNotFound` and unique violations (`23505`) → `ErrUsernameTaken`.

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

`make seed` (or `go run ./cmd/seed`) loads sample data:

- **1000 users**, each with the password `password` (bcrypt-hashed via `pgcrypto`, so seeded accounts can actually log in).
- **1,000,000 notifications**, spread unevenly across users (a long-tailed distribution — low user ids own far more rows than high ones).

The seed runs migrations first, then `TRUNCATE`s and reloads, so it is idempotent and safe to re-run. **It destroys existing data.**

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
make seed            # load 1000 users + 1M notifications (TRUNCATEs first)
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

- **Repository tests** use [`pgxmock`](https://github.com/pashagolub/pgxmock) to verify SQL and error mapping (`pgx.ErrNoRows` → `ErrNotFound`, unique violation → `ErrUsernameTaken`) without a real database.
- **Service tests** cover business logic (bcrypt hashing/verification, login error mapping, default status) against in-memory fakes.
- **Handler tests** exercise routing, validation, and status codes against in-memory fakes via `httptest`.
- **Auth tests** cover the JWT round-trip (sign/verify, wrong secret, expiry) and the middleware (missing/invalid token → 401), including the composed router wiring in `cmd/server`.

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
