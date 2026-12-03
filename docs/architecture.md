# SupportDesk architecture

## 1. Architecture style

Use a modular monolith for the first release: one Go API, one React application, and one PostgreSQL database. Keep module boundaries explicit without introducing microservices prematurely.

```text
React + Vite + TypeScript
          |
       HTTPS / JSON
          |
      Go + Gin API
          |
    PostgreSQL database
```

The frontend must not connect directly to PostgreSQL. All authentication, authorization, validation, and business rules belong in the API.

## 2. Backend modules

- `auth`: registration, login, refresh, logout, password hashing, token lifecycle.
- `users`: current-user profile and administrative user management.
- `tickets`: ticket creation, listing, detail, status changes, assignment.
- `comments`: ticket conversation and visibility rules.
- `activity`: append-only ticket activity history.
- `admin`: operational overview and administrative actions.

Each module should keep its HTTP handlers, service/business logic, and persistence concerns separated. Avoid putting business rules directly in Gin handlers.

## 3. Roles and access boundaries

- `customer`: create tickets and read or comment on tickets they own.
- `agent`: access tickets assigned to them or made available to their support team; update status and communicate with customers.
- `admin`: manage users, assignments, and platform-wide ticket operations.

The API must derive the authenticated user identity from a verified token. Never trust a user ID, role, owner ID, or assignment supplied by the browser as proof of permission. Every ticket read and mutation must enforce ownership or role-based access in the service layer and, where appropriate, in database queries.

## 4. Initial data model

- `users`: identity, email, password hash, role, timestamps, account status.
- `tickets`: customer, subject, description, priority, status, timestamps.
- `ticket_assignments`: ticket, assigned agent, assigning administrator, timestamp.
- `ticket_comments`: ticket, author, body, visibility, timestamps.
- `ticket_activity`: ticket, actor, event type, safe metadata, timestamp.
- `refresh_tokens`: user, token hash, family/session identifier, expiry, revocation and rotation metadata.

Use UUID primary keys, foreign keys, explicit constraints, and indexes for common lookups. Define and review migrations before applying them to any shared or production database.

## 5. API surface (initial target)

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/users/me`
- `GET /api/v1/tickets`
- `POST /api/v1/tickets`
- `GET /api/v1/tickets/:id`
- `PATCH /api/v1/tickets/:id`
- `POST /api/v1/tickets/:id/comments`
- `GET /api/v1/tickets/:id/activity`
- `POST /api/v1/tickets/:id/assignments`
- Administrative endpoints for user management and overview will be added after the core authorization model is tested.

Use consistent JSON error responses, request validation, pagination, and documented status codes. Do not expose internal errors or secrets to clients.

## 6. Authentication and security

- Hash passwords with Argon2id using reviewed parameters and unique salts.
- Issue short-lived, signed access tokens with strict issuer, audience, expiry, and algorithm validation.
- Use opaque, high-entropy refresh tokens; store only their cryptographic hashes.
- Rotate refresh tokens on use and detect reuse within a token family.
- Revoke refresh sessions on logout and relevant account-security events.
- Prefer refresh tokens in `HttpOnly`, `Secure`, appropriately `SameSite` cookies; protect cookie-authenticated state-changing requests against CSRF.
- Keep signing keys and database credentials out of source control; validate required configuration at startup.
- Apply request size limits, rate limits to authentication endpoints, safe CORS allowlists, and structured security-conscious logging.
- Use least-privilege database credentials and parameterized queries.

## 7. Ticket lifecycle

Initial lifecycle: `open` -> `in_progress` -> `resolved` -> `closed`. Define permitted transitions centrally in the ticket service. Reopening should be an explicit, authorized transition rather than an arbitrary status update.

## 8. Frontend structure

Organize the React app by feature: `auth`, `tickets`, `comments`, `admin`, and shared `components`, `lib`, and `routes`. Keep API access in a typed client layer. Represent loading, empty, validation, and error states explicitly. Route guards improve navigation but do not replace API authorization.

## 9. Testing and operational safeguards

- Unit-test domain and service rules, especially role and ownership checks.
- Integration-test handlers and persistence against a disposable PostgreSQL instance.
- Test migrations both forward and, where supported, rollback behavior.
- Add frontend component and API-client tests.
- Run formatting, linting, static analysis, dependency checks, and tests in CI.
- Use synthetic test data only. Do not run destructive acceptance tests against customer or production databases.
- No deployment, production database changes, or merge without explicit approval.

## 10. Decisions to revisit before implementation

Confirm the support-team model (single shared queue versus multiple teams), whether customers can reopen resolved tickets, attachment requirements and storage provider, email notifications, and the exact refresh-cookie/CSRF deployment topology. Keep these out of the first migration until requirements are settled.