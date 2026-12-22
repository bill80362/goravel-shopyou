# Init Goravel Project Design

## Context

The repository contains only the product requirements. Goravel, MariaDB 11.4, local container orchestration, pinned tooling, OpenSpec, and Copilot guidance must exist before feature work begins. The first change must prove that the selected stack is usable without prematurely defining commerce behavior.

## Intent

Create a reproducible, testable application foundation that mirrors the intended production database family and leaves every later proposal with the same commands, checks, and repository rules.

## Goals

- Reproduce the complete local environment from a fresh clone.
- Keep application, development database, and test database isolated.
- Detect MariaDB incompatibilities in automated infrastructure tests.
- Provide one command surface through `make`.
- Establish AI-safe repository boundaries before feature implementation.

## Non-Goals

- Implement any storefront or administrative user journey.
- Choose commerce tables or state-machine structures.
- Add a UI framework or theme.
- Prepare production deployment.

## Anti-Goals

- Require developers to know container internals to perform common tasks.
- Let local tooling versions differ from CI.
- Put application-specific settings directly in Compose or code.
- Hide MariaDB compatibility failures behind mocked database tests.

## Constraints

- Goravel is locked to v1.18.1.
- The build image uses Go 1.26.12; the module `go` directive remains the version required by Goravel.
- Database services use MariaDB 11.4 LTS and `goravel/mysql`.
- No foreign key constraints are added in future business migrations.
- Redis is not allowed in this change.
- Database-backed cache, queue, and session storage are the only supported local modes.
- Queue jobs are stored with state and retry metadata in MariaDB.
- Sensitive values remain outside version control.
- GitHub Actions in this change runs verification only; it does not deploy.
- The first change creates no business-domain tables.

## Approaches Considered

### 1. Fully containerized local workflow

Docker Compose runs the Goravel app, development MariaDB, test MariaDB, and local media volume. Make wraps all developer and CI-equivalent operations.

Advantages:

- Best match for the reproducibility and version-pinning requirements.
- Every developer exercises the same Linux and database environment.
- A single copyable workflow covers onboarding and CI debugging.

Trade-offs:

- Rebuilds are slower than a native Go binary.
- IDE debugging needs a small amount of container configuration.

### 2. Host Go with containerized MariaDB

Go runs directly on the host while only MariaDB runs in Compose.

Advantages:

- Fast Go rebuilds and simpler debugger attachment.

Trade-offs:

- The Go and OS environment can drift between developers.
- The README requirement to provide Goravel through Docker Compose is not met.

### 3. Devcontainer-first workflow

VS Code Dev Containers would own the application toolchain and database remains in Compose.

Advantages:

- Strong editor integration and onboarding.

Trade-offs:

- Adds an editor-specific requirement before the base project exists.
- Duplicates the Docker Compose responsibility without adding first-stage functionality.

### Decision

Use approach 1, the fully containerized workflow. It directly satisfies the approved README requirements and gives later proposals a stable execution contract. Approach 2 weakens reproducibility, while approach 3 adds avoidable tooling complexity.

If the real MariaDB compatibility suite cannot pass with the locked Goravel v1.18.1, Go 1.26.12, and `goravel/mysql` stack, implementation must stop at the compatibility gate. The result must be recorded with failing evidence and resolved through a new or updated large-change proposal before code depends on a driver or framework workaround. The fallback to evaluate is MySQL, not Redis or application-level emulation.

## Architecture

```text
Developer
  -> Makefile
       -> Docker Compose
            -> app (Goravel)
                 -> MariaDB development
                 -> MariaDB test
                 -> local media directory

GitHub Actions
  -> pinned Go toolchain
  -> golangci-lint v2.16.0
  -> go test ./...
```

The application uses environment-driven configuration and only exposes infrastructure health and a placeholder root page. Database compatibility is proven through real integration tests against the test MariaDB service, not mocks.

## File Responsibilities

### Application

- `main.go`: process entry point.
- `bootstrap/app.go`: Goravel application construction and registration.
- `routes/web.go`: root and health route registration.
- `app/http/controllers/home_controller.go`: minimal SSR placeholder response.
- `app/http/controllers/health_controller.go`: health response using a database connectivity service.
- `app/services/health_service.go`: narrow database ping contract for the controller.
- `config/*.go`: typed, environment-driven Goravel settings.
- `database/migrations/`: infrastructure compatibility migrations and future migration location.
- `database/seeders/`: repeatable infrastructure seed registration.
- `tests/feature/`: HTTP smoke tests.
- `tests/integration/`: real MariaDB compatibility tests.

### Infrastructure

- `Dockerfile`: pinned production-like Go build and runtime stages.
- `compose.yaml`: app, MariaDB development, MariaDB test, and local media services.
- `docker/mariadb/init/`: per-container database initialization.
- `.dockerignore`: build-context exclusions.
- `.env.example`: all supported local placeholders with no secrets.
- `Makefile`: the public command interface.

### Quality and repository policy

- `.golangci.yml`: pinned-compatible lint policy.
- `.github/workflows/ci.yml`: test and lint quality gate.
- `AGENTS.md`: cross-tool project rules.
- `.github/muse-instructions.md`: Copilot-specific entry point referencing `AGENTS.md`.
- `.github/instructions/`: path-scoped Go, migration, template, and OpenSpec rules.
- `.github/prompts/`: proposal/apply/review workflow prompts.
- `.github/skills/goravel-development/SKILL.md`: shared Goravel project skill.
- `.vscode/`: shared settings, recommendations, tasks, launch configuration, and MCP placeholders.
- `.gitignore`, `.gitattributes`, and `.editorconfig`: repository hygiene.

## Database Strategy

The development and test databases are separate MariaDB 11.4 containers. The development service is stable across normal starts and is reset only by an explicit destructive Make target. The test service may use a temporary table/data location and is reset before integration tests.

Application code selects the active MySQL-compatible connection through `DB_CONNECTION`. This foundation uses `mariadb` by default and pre-registers a `cloud_sql_mysql` connection that reads Cloud SQL for MySQL host/port/database/credential or DSN placeholders from the environment. No Cloud SQL client, network path, or production migration is enabled in this proposal. A future large-change proposal must verify Private IP or Unix socket connectivity, authentication, IAM, migrations, data migration, rollback, backups, and monitoring before changing production `DB_CONNECTION` to `cloud_sql_mysql`.

Compatibility tests must prove:

1. Migrations can apply and roll back without error.
2. JSON values survive a database round trip.
3. The cache, jobs, and session schemas can be created and queried.
4. A transaction rollbacks both changes and leaves no partial state.
5. A representative uniqueness conflict is reported by the driver.

No business records or domain migrations belong to this change. Infrastructure schema names remain available for later proposals. The initial seed registry is executable but empty of business data: it proves the Seeder path is registered and repeatable without inventing products, users, settings, or other domain records. Later proposals add their own idempotent seeders.

## Health Contract

`GET /health` returns:

```json
{
  "status": "ok",
  "database": "ok"
}
```

with status `200` when the database ping succeeds. If the database ping fails, it returns status `503`, `status: "unhealthy"`, and `database: "error"` without exposing connection details. The response must remain suitable for Cloud Run health checks in later work.

## Local Command Contract

The host machine does not run Go or MariaDB directly. Docker Compose is the only supported local runtime, and all supported commands run through `make`:

- `make up`
- `make down`
- `make restart`
- `make logs`
- `make migrate`
- `make seed`
- `make test`
- `make lint`
- `make fmt`
- `make shell`
- `make reset`

`make reset` must state its destructive behavior and require an explicit confirmation mechanism. Other commands must be non-destructive.

The host prerequisites are limited to Docker with Compose support and `make`. Go formatting, tests, linting, migrations, seeds, application startup, and database access must execute inside containers so local dependency versions do not drift from CI.

## Security and AI Boundaries

- `.env` is never committed.
- `.env.example` contains names and safe placeholders only.
- MCP settings contain placeholder commands and environment references only.
- Database MCP access, if configured, is read-only and points only to local development or test databases.
- No production credentials, module-setting password, payment details, or customer data are accepted by repository AI configuration.
- Merge, production deployment, and paid-module authorization require human action.

## Test Strategy

- Unit/feature tests cover root and health response behavior.
- Integration tests use the real MariaDB 11.4 test service.
- Compose configuration is checked in a repository test or CI shell step.
- Migration/seed idempotency is exercised twice in one clean environment.
- Tests do not skip MariaDB failures.
- Existing no-Redis and no-business-table constraints are asserted through infrastructure tests or CI checks.

## Decisions Left to the Implementer

- The exact Goravel starter command and generated baseline files, provided they produce Goravel v1.18.1.
- Internal dependency wiring between controllers and the health service, while preserving the documented route contract.
- Docker layer layout and cache choices, provided pinned versions and required services remain unchanged.
- Exact test helper names, provided test setup creates an isolated MariaDB test schema.

## Completion Definition

The proposal is complete only when all tasks in `tasks.md` are checked, the plan's verification commands have passed, the OpenSpec specs match the implementation, and the Quick Start is proven from a clean environment.

