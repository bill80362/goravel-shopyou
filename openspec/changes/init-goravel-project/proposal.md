# Init Goravel Project

## Why

ShopYou currently has requirements but no application, local environment, tests, or repository automation. The project needs a reproducible foundation before authentication or commerce features can be added safely.

## What Changes

- Scaffold a Goravel v1.18.1 application with Go build image 1.26.12.
- Add Docker Compose services for the app, MariaDB 11.4 development database, an isolated test database, and local media storage.
- Validate the official Goravel MySQL driver against MariaDB for migrations, JSON fields, database-backed jobs/session tables, and transactions.
- Add a database-backed `/health` endpoint and a minimal server-rendered placeholder page.
- Add repeatable Make targets for lifecycle, migrations, seeds, tests, formatting, linting, and logs.
- Pin formatting and lint tooling and add CI that runs tests and linting only.
- Add `.env.example`, OpenSpec, and VS Code/Copilot development configuration.
- Reserve environment-selectable `mariadb` and `cloud_sql_mysql` connections so a future Cloud SQL migration does not change business code.
- Document a 10-minute first-run Quick Start in the root README.

## Scope

In scope:

- Project and dependency bootstrap.
- Local development and test infrastructure.
- Foundational application configuration and database compatibility proof.
- Developer and AI tooling configuration.
- CI quality gates.
- Repeatable smoke and infrastructure tests.

Out of scope:

- Business-domain migrations or models.
- Member or administrator authentication.
- AdminLTE or storefront themes and asset builds.
- Payment, logistics, invoice, notification, MCP, or other external integrations.
- Redis or any other cache/queue infrastructure.
- Cloud Run deployment, production migration jobs, backups, or monitoring.
- Enabling Cloud SQL, installing a Cloud SQL connector, or migrating production data.

## Impacted Areas

- Root application files and Go configuration.
- Database migration and seed infrastructure.
- Docker and Make automation.
- Test and CI configuration.
- Repository policy and AI/Copilot guidance.
- Root setup documentation.

## Risks

- `goravel/mysql` is not an officially supported MariaDB combination.
- Goravel v1.18.1 targets Go 1.25 while the build image uses Go 1.26.12.
- Database-backed sessions and jobs can fail differently on MariaDB than on MySQL.
- A repository-initialization step is required because the workspace is not yet a Git repository.

## Acceptance Criteria

- A fresh clone reaches a responding `/health` endpoint within 10 minutes by following README commands.
- `/health` confirms database connectivity and returns a non-success response when the database cannot be reached.
- Development and test databases are separate and use MariaDB 11.4.
- The application can run its migrations and seeds twice without errors.
- Smoke tests cover the root page, health endpoint, JSON round-trip, job table, session table, rollback, and MariaDB-specific compatibility.
- `go test ./...` and pinned `golangci-lint` pass locally and in GitHub Actions.
- `.env` and real credentials are ignored and `.env.example` contains placeholders only.
- No Redis service, Cloud Run deployment, authentication, or business-domain table is introduced.
- Cloud SQL is represented only by environment configuration; `DB_CONNECTION=mariadb` remains the default.

## Dependencies

- Docker Desktop or a Docker-compatible runtime.
- Access to the Goravel v1.18.1 Go module source and official installation template.
- Internet access during the initial dependency and image pull.

