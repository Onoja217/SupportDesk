# SupportDesk API

Go/Gin API for SupportDesk.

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

## Registration endpoint

`POST /api/v1/auth/register` accepts a JSON body:

```json
{
  "email": "customer@example.com",
  "password": "a-long-unique-password"
}
```

Public registration always creates a `customer` account; callers cannot choose a role. Passwords must be 12–1024 bytes and are stored only as Argon2id hashes. The response contains only the user ID, normalized email, and role—never the password or password hash.

Expected responses:
- `201 Created`: account created.
- `400 Bad Request`: malformed JSON, unsupported fields, invalid email, or invalid password.
- `409 Conflict`: email is already registered (case-insensitive uniqueness is enforced by PostgreSQL).
- `413 Request Entity Too Large`: request body exceeds 4 KiB.
- `500 Internal Server Error`: generic registration failure; internal details are not returned.
- `503 Service Unavailable`: registration service is not configured.

## Database migrations

Migrations use [goose](https://github.com/pressly/goose). Apply them only to a local or disposable database:

```sh
go run github.com/pressly/goose/v3/cmd/goose@v3.24.1 -dir migrations postgres "$DATABASE_URL" up
```

The initial migration is a no-op baseline. The users migration creates the account table and a case-insensitive unique email index. Do not apply migrations to a shared or production database without a separately approved deployment plan.

## Tests

Unit tests run without PostgreSQL. PostgreSQL repository integration tests run when `DATABASE_URL` is set and require a disposable database with migrations applied. CI provisions disposable PostgreSQL and uses synthetic data. Do not use production credentials or customer data for local development.
