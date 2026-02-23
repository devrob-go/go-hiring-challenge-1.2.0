# Go Hiring Challenge

Go API for catalog and category management, with PostgreSQL persistence, migrations, seeding, and layered architecture (handlers, services, repositories).

## Project Structure

- `cmd/`: CLI entrypoint and commands (`server`, `seed`, `migrate`, `version`)
- `config/`: YAML config loading, env overrides, validation
- `internal/`: API, middleware, bootstrap, routes, services, repositories, models
- `pkg/`: shared packages (`logger`, `response`)
- `migrations/postgresql/`: Goose SQL migrations

## Quick Start

### Run with Docker

```bash
make docker-up
```

Starts:

- PostgreSQL on `localhost:5432`
- API on `localhost:8484`

Stop services:

```bash
make docker-down
```

### Run Locally

1. Start PostgreSQL (for example with Docker):
```bash
docker compose up -d postgres
```

2. Run migrations:
```bash
make migrate-up
```

3. Seed data:
```bash
make seed
```

4. Start API:
```bash
make run
```

Useful commands:

- `make tidy`
- `make fmt`
- `make test`
- `make migrate-down`
- `make migrate-fresh`

## CLI Commands

```bash
go run cmd/main.go server
go run cmd/main.go seed
go run cmd/main.go migrate up
go run cmd/main.go migrate down
go run cmd/main.go migrate clean
go run cmd/main.go version
```

## Configuration

Default config file path is `config/config.yaml`.

You can override it with:

```bash
CONFIG_FILE=/path/to/config.yaml go run cmd/main.go server
```

Supported env overrides:

- `APP_NAME`, `APP_VERSION`, `APP_ENV`
- `HTTP_HOST`, `HTTP_PORT`
- `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_MIGRATIONS_DIR`

Example config template: `config/config.example.yaml`.

## API Endpoints (Current Runtime)

Routes currently registered without version prefix:

- `GET /health`
- `GET /catalog`
- `GET /catalog/:code`
- `GET /categories`
- `POST /categories`

Catalog query parameters:

- `offset`: default `0`
- `limit`: default `10`, min `1`, max `100`
- `category`: case-insensitive category code filter
- `price_lt`: non-negative decimal filter (`price < value`)

Example:

```bash
curl "http://localhost:8484/catalog?category=CLOTHING&price_lt=12.00&offset=0&limit=10"
```

## Seed Behavior

`seed` is idempotent in result set:

- Runs pending migrations (`goose up`)
- Truncates `product_variants`, `products`, `categories`
- Resets identities
- Re-inserts the same deterministic seed data

Running `seed` multiple times does not duplicate rows.

## Testing

Run all tests:

```bash
make test
```

Repository integration tests can also be run directly with:

```bash
INTEGRATION_TEST_DSN="postgres://postgres:password@localhost:5432/challenge?sslmode=disable" go test ./internal/repository -run Integration -v
```

## Notes

- Assignment details: [ASSIGNMENT.md](ASSIGNMENT.md)
