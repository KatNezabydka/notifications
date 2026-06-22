# Notifications API

A small CRUD REST API for notifications, built with **Go** (standard library `net/http`) and **PostgreSQL**. Ships with tests, a multi-stage Docker build, `docker compose`, and a `Makefile`.

## Notification model

| Field       | Type      | Notes                                          |
|-------------|-----------|------------------------------------------------|
| `id`        | int64     | Auto-generated primary key                     |
| `text`      | string    | Required                                       |
| `status`    | string    | One of `unread`, `read`, `archived` (default `unread`) |
| `user_id`   | int64     | Required, the owning user                      |
| `timestamp` | timestamp | Set by the database on creation (RFC 3339)     |

## Project layout

```
.
├── cmd/server/main.go            # entrypoint: config, DB connect, migrate, HTTP server
├── internal/db/db.go             # Postgres connection pool + schema migration
├── internal/notification/
│   ├── model.go                  # domain types + validation
│   ├── store.go                  # Postgres-backed CRUD
│   ├── store_test.go             # store tests (sqlmock)
│   ├── handler.go                # HTTP handlers + routing
│   └── handler_test.go           # handler tests (in-memory fake)
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── README.md
```

## API endpoints

Base path: `/notifications`

| Method | Path                  | Description            | Success |
|--------|-----------------------|------------------------|---------|
| POST   | `/notifications`      | Create a notification  | 201     |
| GET    | `/notifications`      | List all notifications | 200     |
| GET    | `/notifications/{id}` | Get one notification   | 200     |
| PUT    | `/notifications/{id}` | Update a notification  | 200     |
| DELETE | `/notifications/{id}` | Delete a notification  | 204     |
| GET    | `/healthz`            | Health check           | 200     |

Request/response bodies are JSON. Errors return `{"error": "..."}`.

## Configuration

The server is configured via environment variables:

| Variable       | Default                                                                       |
|----------------|-------------------------------------------------------------------------------|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/notifications?sslmode=disable`   |
| `HTTP_ADDR`    | `:8080`                                                                       |

The schema is created automatically on startup (idempotent `CREATE TABLE IF NOT EXISTS`).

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
make run       # go run ./cmd/server
```

## Make targets

```bash
make help          # list all targets
make build         # build ./bin/server
make run           # run the server
make test          # run all tests
make vet           # go vet
make fmt           # gofmt -s
make lint          # run golangci-lint (auto-installs pinned version)
make lint-fix      # run golangci-lint with autofix
make docker-build  # build the Docker image
make up / down     # docker compose lifecycle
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

- **Store tests** use [`go-sqlmock`](https://github.com/DATA-DOG/go-sqlmock) to verify SQL and error mapping (e.g. `sql.ErrNoRows` → `ErrNotFound`) without a real database.
- **Handler tests** exercise routing, validation, and status codes against an in-memory fake service via `httptest`.

## Example requests

```bash
# Create
curl -s -X POST localhost:8080/notifications \
  -H 'Content-Type: application/json' \
  -d '{"text":"Welcome!","user_id":42}'

# List
curl -s localhost:8080/notifications

# Get one
curl -s localhost:8080/notifications/1

# Update
curl -s -X PUT localhost:8080/notifications/1 \
  -H 'Content-Type: application/json' \
  -d '{"text":"Welcome back!","status":"read"}'

# Delete
curl -s -X DELETE localhost:8080/notifications/1 -i
```
