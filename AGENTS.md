# ShopYou Development Guide

## Source of Truth

- Product, architecture, security, tenant, and data rules: [README.md](README.md).
- Active implementation proposal and verification requirements: `openspec/changes/init-goravel-project/`.
- Repository-wide AI workflow: this file. More specific `.github/instructions/` files apply only to matching paths.

When a request conflicts with README or OpenSpec, stop and reconcile it before changing code.

## Foundation

- Goravel v1.18.1 with the Go toolchain defined by the pinned `golang:1.26.12` Docker image.
- MariaDB 11.4 is the default local and initial production backend.
- `DB_CONNECTION=mariadb` is the default. `cloud_sql_mysql` is reserved through environment configuration and is not enabled until a separate integration and migration proposal passes.
- Database cache, queue, and session state use MariaDB-compatible storage; Redis is forbidden.
- Database foreign key constraints are forbidden.
- First-phase scope contains no authentication, business migrations, AdminLTE, storefront theme, external service integration, or Cloud Run deployment.

## Docker-Only Commands

Run project operations through `make`; do not use host-native Go or MariaDB:

- `make up`, `make down`, `make restart`, `make logs`
- `make migrate`, `make seed`
- `make test`, `make fmt`, `make lint`
- `make shell`
- `make reset CONFIRM_RESET=reset-all-data` is the only destructive workflow and requires the literal token.

## Architecture

- HTTP handlers live in `app/http/controllers/`.
- Application behavior lives in `app/services/`.
- Environment-backed application configuration lives in `config/`.
- Routes are registered in `routes/`.
- Database migrations and seeders live in `database/`.
- Feature, integration, and infrastructure tests live under `tests/`.

Keep endpoints small. Never expose database queries, connection strings, credentials, or underlying health errors in responses or logs.

## Testing and Quality

- Use test-driven development: write and observe the focused failing test before implementation.
- Test MariaDB behavior through the real `mariadb-test` service; never use the development database for tests.
- Keep tests deterministic and clean up only test-database state.
- Run `make fmt`, `make test`, and `make lint` before completion.
- Preserve pinned versions in `Dockerfile`, `Makefile`, `.golangci.yml`, and CI.

## OpenSpec Workflow

- Use OpenSpec for new behavior and large architecture or data changes.
- Keep an active proposal, design, delta specification, and tasks before implementation.
- A proposal that changes tenancy, production database providers, deployment, or data movement requires explicit human approval and a documented rollback plan.
- Small documentation-only or configuration-only corrections may use the lightweight correction workflow when they do not change accepted behavior.

## Git Policy

- Work on a feature branch, never directly on `main`.
- Use focused commits after the relevant verification passes.
- Do not rewrite shared history, amend without permission, or push/merge automatically.
- Commit real behavior and documentation; never commit `.env`, tokens, credentials, production data, or personal information.

## Human-Only Actions

Ask for human approval before production migrations, production Cloud SQL switching, destructive data cleanup, secret rotation, publishing, pushing shared branches, merging, or deployment.
