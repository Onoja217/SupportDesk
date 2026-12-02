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
go test ./...
go run ./cmd/api
```

The server listens on `:8080` by default. `GET /healthz` checks process liveness; `GET /readyz` checks database connectivity.

Do not use production credentials or customer data for local development.
