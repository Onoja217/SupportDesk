# SupportDesk

A portfolio-grade customer support ticketing platform built with a React + TypeScript frontend, a Go + Gin API, and PostgreSQL.

## Project status

**Planning and initial setup.** This repository is not deployed and is not intended for production use yet.

## Planned stack

- Frontend: React, Vite, TypeScript
- Backend: Go, Gin
- Database: PostgreSQL
- Authentication: short-lived JWT access tokens and rotating refresh tokens

## Planned roles

- Customer
- Support agent
- Administrator

## Authentication configuration

The API requires `DATABASE_URL` and `JWT_SIGNING_KEY`. Set `JWT_SIGNING_KEY` to a randomly generated secret containing at least 32 bytes; do not commit it to the repository. Access tokens use HS256, include issuer and audience claims, and expire after 15 minutes.

The API currently exposes customer registration and login. Login attempts are limited to 10 per source IP per minute using the direct TCP peer address (forwarded headers are deliberately not trusted). The in-memory limiter is bounded to 10,000 tracked source addresses and is process-local; it is suitable only as a basic single-instance safeguard. Before running behind a reverse proxy or with multiple API instances, configure a trusted-proxy-aware client identity and shared distributed rate limiter. Refresh-token rotation, logout, token revocation, account-based throttling, and protected ticket routes are not yet implemented.

## Development principles

- The browser communicates with the Go API; it never connects directly to PostgreSQL.
- Authorization is enforced by the backend on every protected operation.
- Passwords are stored using a modern password-hashing algorithm.
- Refresh tokens are stored hashed, rotated on use, and revocable.
- Changes are developed on isolated branches and validated with automated tests.

## Current scope

The first implementation will cover authentication, ticket creation and management, comments, assignment, activity history, and role-based administration.

See `docs/architecture.md` and `docs/implementation-plan.md` for the initial design and delivery sequence.