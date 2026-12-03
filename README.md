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

The API currently exposes customer registration and login. Refresh-token rotation, logout, token revocation, rate limiting, and protected ticket routes are not yet implemented.

## Development principles

- The browser communicates with the Go API; it never connects directly to PostgreSQL.
- Authorization is enforced by the backend on every protected operation.
- Passwords are stored using a modern password-hashing algorithm.
- Refresh tokens are stored hashed, rotated on use, and revocable.
- Changes are developed on isolated branches and validated with automated tests.

## Current scope

The first implementation will cover authentication, ticket creation and management, comments, assignment, activity history, and role-based administration.

See `docs/architecture.md` and `docs/implementation-plan.md` for the initial design and delivery sequence.