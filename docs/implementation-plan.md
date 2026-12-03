# SupportDesk implementation plan

## Phase 0 — Repository and design baseline

- [x] Create the dedicated public repository.
- [x] Add the project overview and initial architecture blueprint.
- [x] Work from an isolated feature branch for ongoing setup.
- [ ] Add repository-level contribution and security guidance.
- [ ] Define branch protection and required CI checks before accepting contributions.

## Phase 1 — Backend foundation

- [x] Establish Go module, application entry point, configuration validation, and graceful shutdown.
- [x] Add Gin router, health/readiness endpoints, request IDs, structured logging, and recovery middleware.
- [x] Add PostgreSQL connection management and migration tooling.
- [x] Define domain types, repository contracts, and the ticket application-service boundary.
- [x] Add disposable PostgreSQL integration-test workflow.

**Exit evidence:** `go test ./...`, static analysis, migration tests, and PostgreSQL integration tests pass in CI.

## Phase 2 — Authentication and authorization

- [ ] Implement registration and login with Argon2id password hashing.
- [ ] Implement short-lived JWT access tokens with strict claim validation.
- [ ] Implement hashed, rotating, revocable refresh tokens and secure cookie/CSRF strategy.
- [ ] Implement logout and session revocation.
- [ ] Add role and ownership authorization tests for customer, agent, and admin.

**Exit evidence:** tests cover invalid credentials, token expiry, refresh rotation, refresh reuse, logout, role escalation attempts, and cross-customer ticket access.

## Phase 3 — Ticket workflows

- [ ] Create ticket schema and migrations.
- [ ] Implement customer ticket creation and scoped listing/detail.
- [ ] Implement status transitions and validation.
- [ ] Implement comments and activity history.
- [ ] Implement assignment and agent queue access.

**Exit evidence:** integration tests verify lifecycle transitions, ownership boundaries, assignment rules, pagination, and activity recording.

## Phase 4 — Frontend foundation and workflows

- [ ] Establish React/Vite/TypeScript app, routing, typed API client, and design tokens.
- [ ] Build registration, login, session handling, and protected navigation.
- [ ] Build customer ticket list, creation, detail, and conversation views.
- [ ] Build agent queue, assignment, and ticket-workspace views.
- [ ] Build admin user and ticket overview views.
- [ ] Add responsive, accessible loading, empty, validation, and error states.

**Exit evidence:** component and end-to-end tests cover core customer and agent journeys.

## Phase 5 — Hardening and portfolio readiness

- [ ] Add CI for Go, frontend, migrations, and security checks.
- [ ] Review dependency and secret handling.
- [ ] Add API documentation and local development instructions.
- [ ] Add synthetic demo seed data and screenshots.
- [ ] Conduct an independent security and code review.
- [ ] Prepare deployment configuration only after explicit approval.

**Exit evidence:** reproducible local setup, green CI, documented test evidence, resolved high-severity findings, and independent review.

## Working rules

- Keep implementation on focused branches and use pull requests for review.
- Do not merge or deploy without explicit user approval.
- Do not change production systems or use real customer data for tests.
- Prefer free or low-cost tooling where it does not compromise security or test quality.
- Do not mark a phase complete without observable evidence.