# SupportDesk API

Go/Gin API foundation for SupportDesk.

## Requirements
- Go 1.24+
- PostgreSQL 15+

## Local setup
1. Create a local PostgreSQL database named `supportdesk`.
2. Copy `.env.example` to `.env` and set `DATABASE_URL`. The application currently reads environment variables directly; load the file in your shell or development environment.
3. From this directory, run:

```sh
go mod tidy
go run github.com/pressly/goose/v3/cmd/goose@v3.24.1 -dir migrations postgres "$DATABASE_URL" up
go test ./...
go run ./cmd/api
```

The server listens on `:8080` by default. `GET /healthz` checks process liveness; `GET /readyz` checks database connectivity. Every response includes a server-generated `X-Request-ID`; request logs use structured JSON fields.

## Database migrations

Migrations use [goose](https://github.com/pressly/goose). Apply them only to a local or disposable database:

```sh
go run github.com/pressly/goose/v3/cmd/goose@v3.24.1 -dir migrations postgres "$DATABASE_URL" up
```

The initial migration is a no-op baseline. Application tables will be introduced in later, separately reviewed migrations after the domain and authorization rules are finalized.

## Tests

Unit tests run without PostgreSQL. The PostgreSQL integration test runs when `DATABASE_URL` is set and verifies connectivity and migration state. Use synthetic data and a disposable database only.

Do not use production credentials or customer data for local development.
