# Project Foundation Specification

## ADDED Requirements

### Requirement: Reproducible local application foundation

The system SHALL provide a Docker Compose workflow that starts the Goravel application, MariaDB 11.4 development database, MariaDB 11.4 test database, and local media storage without Redis.

#### Scenario: Fresh local start

- **WHEN** a developer runs the documented bootstrap and `make up` commands from a fresh clone
- **THEN** the application starts
- **AND** the Goravel process runs inside a container rather than directly on the host
- **AND** the development database is available only to the application stack
- **AND** the test database is isolated from development data
- **AND** the complete setup completes within 10 minutes after dependencies and images are available

### Requirement: Pinned build toolchain

The system SHALL pin Goravel to v1.18.1, use Go 1.26.12 as the build image, and use golangci-lint v2.16.0 for local and CI verification.

#### Scenario: Toolchain verification

- **WHEN** the project is inspected or built locally and in CI
- **THEN** Goravel resolves to v1.18.1
- **AND** container builds use Go 1.26.12
- **AND** linting uses golangci-lint v2.16.0

### Requirement: MariaDB compatibility

The system SHALL use `goravel/mysql` against MariaDB 11.4 and SHALL prove migration, JSON, database queue/session, rollback, and uniqueness behavior with real integration tests.

#### Scenario: Successful compatibility round trip

- **WHEN** the MariaDB integration suite runs against a clean test database
- **THEN** schema setup succeeds
- **AND** JSON data survives a round trip
- **AND** cache, queue, and session records can be created and queried
- **AND** rollback leaves all transaction changes unapplied
- **AND** uniqueness violations surface as errors

#### Scenario: Incompatible MariaDB behavior

- **WHEN** an infrastructure compatibility test fails
- **THEN** the test command fails non-zero
- **AND** CI does not pass
- **AND** the failure is not hidden or skipped

### Requirement: Idempotent database setup

The system SHALL allow migrations and required infrastructure seeds to run twice in sequence without duplicate rows or command errors.

#### Scenario: Repeated setup

- **WHEN** `make migrate` and `make seed` each run twice against a clean database
- **THEN** each command exits successfully
- **AND** the initial seed registry creates no fictitious business data
- **AND** the infrastructure state remains valid

### Requirement: Environment-selectable MySQL-compatible backend

The system SHALL select the active MySQL-compatible database connection from `DB_CONNECTION`, defaulting to `mariadb`, and SHALL reserve a `cloud_sql_mysql` connection configured entirely through environment values.

#### Scenario: MariaDB default

- **WHEN** `DB_CONNECTION` is unset or set to `mariadb`
- **THEN** the application uses the local or self-hosted MariaDB connection configuration
- **AND** no Cloud SQL setting is required

#### Scenario: Future Cloud SQL selection

- **WHEN** deployment configuration sets `DB_CONNECTION=cloud_sql_mysql`
- **THEN** the application resolves Cloud SQL for MySQL host/port/database/credential or DSN values from environment configuration
- **AND** business code does not need a database-provider change
- **AND** enabling this selection in production remains blocked until a separate Cloud SQL integration and migration proposal passes its tests

### Requirement: Health endpoint

The system SHALL expose `GET /health` and report database readiness without leaking connection details.

#### Scenario: Healthy database

- **WHEN** the database accepts a ping
- **THEN** `/health` returns HTTP 200
- **AND** the response identifies application and database status as healthy

#### Scenario: Unavailable database

- **WHEN** the database does not accept a ping
- **THEN** `/health` returns HTTP 503
- **AND** the response identifies unhealthy database state
- **AND** no host, credential, query, or driver secret appears in the response

### Requirement: Minimal server-rendered application

The system SHALL expose a minimal server-rendered placeholder at `/` and SHALL NOT include authentication or business-domain features.

#### Scenario: Placeholder request

- **WHEN** a client requests `/`
- **THEN** the application returns a successful server-rendered response
- **AND** the response identifies ShopYou as not yet configured for business features

### Requirement: Standard developer commands

The system SHALL route supported local operations through documented Make targets.

#### Scenario: Supported operations

- **WHEN** a developer uses the README
- **THEN** the project provides Make targets for start, stop, restart, logs, migration, seed, test, lint, format, shell, and reset
- **AND** Go, MariaDB, test, migration, seed, lint, and formatting operations execute through Docker Compose
- **AND** destructive reset behavior requires explicit confirmation

### Requirement: Development safety

The system SHALL keep secrets, production credentials, and real personal data outside version control.

#### Scenario: Environment template review

- **WHEN** the repository is reviewed before use
- **THEN** `.env` and local credential files are ignored
- **AND** `.env.example` contains placeholder values only
- **AND** VS Code MCP examples contain environment references rather than secrets

### Requirement: Verification-only CI

The system SHALL run tests and linting in GitHub Actions without deploying or mutating production resources.

#### Scenario: Pull request verification

- **WHEN** a pull request or relevant branch push runs CI
- **THEN** dependencies install with locked versions
- **AND** unit, feature, and integration checks run
- **AND** golangci-lint runs
- **AND** no deployment step exists

### Requirement: First-stage scope exclusion

The system SHALL NOT include business-domain migrations, authentication, AdminLTE, storefront themes, external integrations, Redis, or production deployment as part of this foundation.

#### Scenario: Scope audit

- **WHEN** the first-stage change is reviewed
- **THEN** no excluded capability is present
- **AND** later proposals can build on the foundation without removing first-stage compatibility infrastructure

