# Init Goravel Project Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Establish a reproducible Goravel, MariaDB, test, quality-gate, and AI-development foundation without implementing commerce behavior.

**Architecture:** A pinned Goravel application runs with MariaDB 11.4 and an isolated MariaDB test service through Docker Compose. The application exposes only a placeholder page and database-aware health endpoint; Make provides the stable command contract used locally and in CI.

**Tech Stack:** Goravel v1.18.1, Go 1.26.12 build image, MariaDB 11.4 LTS, `goravel/mysql`, Docker Compose, Make, golangci-lint v2.16.0, GitHub Actions, OpenSpec, VS Code/Copilot.

**Spec:** `openspec/changes/init-goravel-project/{proposal.md,design.md,specs/project-foundation/spec.md}`

## Global Constraints

- Goravel is locked to v1.18.1; upgrading Go or Goravel requires a future large-change proposal.
- The build image uses Go 1.26.12 while `go.mod` keeps the Go version required by Goravel.
- Development and test databases use MariaDB 11.4 LTS through `goravel/mysql`.
- `DB_CONNECTION` defaults to `mariadb`; `cloud_sql_mysql` is reserved through environment configuration but is not enabled or tested against production in this change.
- Cache, queue, and session state use MariaDB; Redis is forbidden.
- All Go, MariaDB, migration, seed, test, lint, and formatting operations run inside Docker; host-native Go/MariaDB execution is not supported.
- No business-domain migration, authentication, AdminLTE, theme, external integration, or Cloud Run deployment belongs to this change.
- Database foreign key constraints are forbidden.
- Secrets, production credentials, personal data, and real MCP tokens must not enter version control.
- Every supported routine command must run through `make`.
- All new behavior uses tests first, and each task ends with a focused commit.

## Review Focus

- Database is unavailable: `/health` returns 503 and never exposes connection details; covered in Task 5.
- A second migration or seed run sees existing state: commands exit successfully without duplicates; covered in Task 4.
- Test setup accidentally uses the development database: isolation assertions fail before tests proceed; covered in Task 3.
- MariaDB accepts schema creation but rejects a later feature such as JSON, cache/queue/session persistence, or rollback: real integration cases cover each operation in Task 4.
- CI appears green while using a different linter or Go version: dependency and version assertions compare exact pinned values in Tasks 1 and 7.

## File Map

Application and database:

- `main.go`, `bootstrap/app.go`, `routes/web.go`
- `config/database.go`, `config/cache.go`, `config/queue.go`, `config/session.go`
- `app/http/controllers/{home_controller.go,health_controller.go}`
- `app/services/health_service.go`
- `database/migrations/`, `database/seeders/`
- `tests/feature/`, `tests/integration/`, `tests/testutil/`

Local infrastructure:

- `compose.yaml`, `Dockerfile`, `.dockerignore`
- `docker/mariadb/init/`
- `.env.example`, `Makefile`

Quality and AI environment:

- `go.mod`, `go.sum`, `.golangci.yml`
- `.github/workflows/ci.yml`
- `AGENTS.md`, `.github/muse-instructions.md`
- `.github/instructions/*.instructions.md`
- `.github/prompts/*.prompt.md`
- `.github/skills/goravel-development/SKILL.md`
- `.vscode/{settings,extensions,tasks,launch,mcp}.json`
- `.gitignore`, `.gitattributes`, `.editorconfig`

Documentation:

- `README.md`

---

### Task 1: Initialize the Repository Baseline

**Files:**
- Create: `.gitignore`, `.gitattributes`, `.editorconfig`
- Create: `go.mod`, `go.sum`, `main.go`
- Modify: `README.md`
- Test: repository script or CI assertion for pinned modules

**Interfaces:**
- Consumes: approved `init-goravel-project` design.
- Produces: a Git repository on `main` with a `feat/init-goravel-project` branch and a pinned Goravel module baseline.

- [ ] **Step 1: Record the initial baseline before scaffolding**

Run Git initialization in the repository root, create `main`, commit the existing README and accepted OpenSpec planning files, and create `feat/init-goravel-project`. Preserve all existing content.

- [ ] **Step 2: Verify the current baseline**

Run: `git status --short`

Expected: no untracked or modified files after the baseline commit and the active branch is `feat/init-goravel-project`.

- [ ] **Step 3: Scaffold with Goravel v1.18.1**

Use the official Goravel v1.18.1 scaffold command, selecting the framework default structure needed by the plan. Do not add business packages or external services.

- [ ] **Step 4: Pin module dependencies**

Set `go.mod` to require Goravel v1.18.1, retain the Go directive required by that release, and pin transitive dependencies in `go.sum`.

- [ ] **Step 5: Add repository-wide exclusions**

Ignore `.env`, local database/media state, build output, IDE-private settings, coverage reports, and credential files while keeping `.env.example` and shared VS Code configuration trackable.

- [ ] **Step 6: Verify the scaffold**

Run: `go test ./...`

Expected: PASS with the generated baseline and no business-domain tests.

- [ ] **Step 7: Verify the exact framework version**

Run: `go list -m github.com/goravel/framework`

Expected: the output identifies `v1.18.1`.

- [ ] **Step 8: Commit**

```bash
git add -A
git commit -m "feat(foundation): scaffold goravel application"
```

### Task 2: Add the Containerized Local Environment

**Files:**
- Create: `Dockerfile`, `.dockerignore`, `compose.yaml`
- Create: `docker/mariadb/init/development.sql`
- Create: `docker/mariadb/init/test.sql`
- Create: `.env.example`
- Test: `tests/infrastructure/compose_test.go`

**Interfaces:**
- Consumes: Task 1 application.
- Produces: services named `app`, `mariadb`, and `mariadb-test`, plus an isolated media bind mount or named volume.

- [ ] **Step 1: Write the failing Compose contract test**

Create a test that loads `compose.yaml` and asserts exact services `app`, `mariadb`, and `mariadb-test`; MariaDB images equal `mariadb:11.4`; Redis is absent; the application depends on both databases; and the app build uses the Go 1.26.12 Dockerfile stage.

- [ ] **Step 2: Run the failing test**

Run: `go test ./tests/infrastructure -run TestComposeContract -v`

Expected: FAIL because `compose.yaml` does not exist.

- [ ] **Step 3: Add the multistage Dockerfile**

Use `golang:1.26.12` for the pinned build stage, build the Goravel executable, and copy only runtime requirements into a minimal final image. Do not install Redis.

- [ ] **Step 4: Add Compose services**

Define a development MariaDB service, a separate test MariaDB service, the application, one local media mount, health checks, and explicit development/test credentials sourced from `.env.example`-documented variables.

- [ ] **Step 5: Add idempotent database initialization**

Create initialization scripts for the development and test databases. The scripts create service-specific databases and users without foreign key or business tables.

- [ ] **Step 6: Add the environment template**

Document application, development database, test database, local storage, cache, queue, session, and future provider placeholders. Use safe example values only.

- [ ] **Step 7: Verify the contract test and rendered Compose model**

Run:

```bash
go test ./tests/infrastructure -run TestComposeContract -v
docker compose config
```

Expected: PASS and a valid rendered Compose configuration.

- [ ] **Step 8: Start and inspect the infrastructure**

Run: `docker compose up -d mariadb mariadb-test`

Expected: both database services become healthy and use MariaDB 11.4.

- [ ] **Step 9: Commit**

```bash
git add Dockerfile .dockerignore compose.yaml docker .env.example tests/infrastructure
git commit -m "chore(dev): add reproducible docker environment"
```

### Task 3: Add Environment Configuration and Test Isolation

**Files:**
- Create: `config/database.go`, `config/cache.go`, `config/queue.go`, `config/session.go`
- Create: `tests/testutil/database.go`, `tests/integration/test_environment_test.go`
- Modify: Goravel bootstrap/config registration as generated
- Test: `tests/integration/test_environment_test.go`

**Interfaces:**
- Consumes: Compose database service environment variables from Task 2.
- Produces: `testutil.OpenTestDatabase(t)` and configuration keys for `DB_*`, `CACHE_DRIVER`, `QUEUE_CONNECTION`, and `SESSION_DRIVER`.

- [ ] **Step 1: Write the failing test isolation case**

Add a test that reads the resolved test database name and refuses to run unless it differs from the development database name and ends in a test-specific suffix.

- [ ] **Step 2: Run the failing test**

Run: `go test ./tests/integration -run TestDatabaseIsolation -v`

Expected: FAIL until test-specific configuration is wired.

- [ ] **Step 3: Configure development and test database connections**

Map `DB_*` and `DB_TEST_*` environment values into Goravel configuration. Default cache, queue, and session drivers to database-backed modes.

- [ ] **Step 4: Add test database helpers**

Implement `OpenTestDatabase(t testing.TB)` to use only the test connection, verify isolation, and provide a cleanup path that truncates test tables without touching development state.

- [ ] **Step 5: Verify isolation**

Run: `go test ./tests/integration -run TestDatabaseIsolation -v`

Expected: PASS; the test proves distinct database names.

- [ ] **Step 6: Commit**

```bash
git add config bootstrap tests/testutil tests/integration
git commit -m "test(database): isolate integration environment"
```

### Task 4: Prove MariaDB Compatibility and Idempotent Setup

**Files:**
- Create: infrastructure compatibility migrations under `database/migrations/`
- Create: repeatable seed registration under `database/seeders/`
- Create: `tests/integration/mariadb_compatibility_test.go`
- Test: `tests/integration/mariadb_compatibility_test.go`

**Interfaces:**
- Consumes: `testutil.OpenTestDatabase(t)` from Task 3.
- Produces: migration and seed commands for infrastructure schemas, with verified JSON, cache/queue/session, rollback, and uniqueness behavior.

- [ ] **Step 1: Write failing compatibility tests**

Add separate tests named `TestMigrationsAreIdempotent`, `TestJSONRoundTrip`, `TestCacheQueueAndSessionTables`, `TestTransactionRollback`, and `TestUniqueConstraintError`. Each test must run against the real test MariaDB service.

- [ ] **Step 2: Run the tests to confirm failure**

Run: `go test ./tests/integration -run 'Test(Migration|JSON|Cache|Transaction|Unique)' -v`

Expected: FAIL because infrastructure migrations and schemas are not present.

- [ ] **Step 3: Add minimal infrastructure migrations**

Add only the schema required for cache, jobs, sessions, and a temporary JSON/uniqueness compatibility fixture. Do not add member, order, product, inventory, or other domain tables.

- [ ] **Step 4: Add repeatable infrastructure seed logic**

Register the initial seed set as an executable no-op. Do not create fictitious business data; later proposals add their own idempotent seeders with stable natural keys.

- [ ] **Step 5: Implement the minimal test fixtures**

Insert and query representative data through Goravel's MySQL driver. Use an actual transaction rollback and a unique constraint conflict.

- [ ] **Step 6: Run compatibility tests**

Run: `go test ./tests/integration -run 'Test(Migration|JSON|Cache|Transaction|Unique)' -v`

Expected: PASS against MariaDB 11.4.

- [ ] **Step 7: Verify repeated setup outside the test process**

Run migration and seed twice against a clean development database.

Expected: all four commands exit zero and the second run creates no duplicate infrastructure rows.

- [ ] **Step 8: Commit**

```bash
git add database tests/integration
git commit -m "test(database): prove mariadb compatibility"
```

### Task 5: Add Placeholder and Health Endpoints

**Files:**
- Create: `app/http/controllers/home_controller.go`
- Create: `app/http/controllers/health_controller.go`
- Create: `app/services/health_service.go`
- Create: `routes/web.go`
- Create: `tests/feature/home_test.go`
- Create: `tests/feature/health_test.go`
- Test: `tests/feature/`

**Interfaces:**
- Consumes: `testutil.OpenTestDatabase(t)` and Goravel route registration.
- Produces: `GET /`, `GET /health`, and `HealthService.Check(ctx) error`.

- [ ] **Step 1: Write the failing root test**

Assert `GET /` returns HTTP 200, HTML content type, and ShopYou placeholder copy.

- [ ] **Step 2: Write the failing healthy database test**

Assert `GET /health` returns HTTP 200 and a JSON body with `status` and `database` both equal to `ok`.

- [ ] **Step 3: Write the failing unavailable database test**

Inject a health service whose database check returns an error. Assert HTTP 503, `status` equal to `unhealthy`, `database` equal to `error`, and that the secret error text is absent.

- [ ] **Step 4: Run the feature tests to confirm failure**

Run: `go test ./tests/feature -run 'Test(Home|Health)' -v`

Expected: FAIL because routes, controllers, and services are not implemented.

- [ ] **Step 5: Implement the health contract**

Add `HealthService.Check(ctx context.Context) error`, pinging only the configured application database. Expose no query or connection details.

- [ ] **Step 6: Implement routes and controllers**

Register `/` and `/health`; render a minimal HTML placeholder for `/`; map health success and failure to the exact JSON contract.

- [ ] **Step 7: Run feature tests**

Run: `go test ./tests/feature -v`

Expected: PASS with all three response cases.

- [ ] **Step 8: Commit**

```bash
git add app routes tests/feature
git commit -m "feat(foundation): add health and placeholder endpoints"
```

### Task 6: Add the Make Command Contract

**Files:**
- Create: `Makefile`
- Test: Make target inspection or integration shell test
- Modify: `README.md`

**Interfaces:**
- Consumes: Compose services, application commands, and tests from Tasks 1-5.
- Produces: the approved target names and consistent exit statuses.

- [ ] **Step 1: Write the failing command-contract test**

Assert the Makefile defines `up`, `down`, `restart`, `logs`, `migrate`, `seed`, `test`, `lint`, `fmt`, `shell`, and `reset`; assert `reset` is the only target with a destructive confirmation.

- [ ] **Step 2: Run the contract test**

Run: `go test ./tests/infrastructure -run TestMakeTargets -v`

Expected: FAIL because `Makefile` does not exist.

- [ ] **Step 3: Implement non-destructive Make targets**

Use Docker Compose for application commands and set each target to propagate failures. `fmt` must run `gofmt`; `lint` must invoke the pinned lint command.

- [ ] **Step 4: Implement reset safely**

Require a literal confirmation token or interactive confirmation before removing development volumes. Do not allow a plain `make reset` to delete data silently.

- [ ] **Step 5: Verify commands**

Run:

```bash
make up
make migrate
make seed
make test
make logs
make down
```

Expected: each command exits zero in sequence and the application remains reachable after startup.

- [ ] **Step 6: Commit**

```bash
git add Makefile README.md tests/infrastructure
git commit -m "chore(dev): standardize project commands"
```

### Task 7: Pin Formatting, Linting, and CI

**Files:**
- Create: `.golangci.yml`
- Create: `.github/workflows/ci.yml`
- Modify: `Dockerfile`, `Makefile`
- Test: lint/version assertion in `tests/infrastructure`

**Interfaces:**
- Consumes: working test command from Task 6.
- Produces: local and CI commands that use identical Go and golangci-lint versions.

- [ ] **Step 1: Write the failing version-pinning test**

Assert `.golangci.yml`, Dockerfile, Makefile, and CI all reference the approved exact versions and that CI contains no deploy job.

- [ ] **Step 2: Run the pinning test**

Run: `go test ./tests/infrastructure -run TestToolchainPins -v`

Expected: FAIL until pinning files are added.

- [ ] **Step 3: Configure gofmt and golangci-lint**

Add `.golangci.yml` suitable for Goravel Go code. Make the local lint target install or invoke exactly `golangci-lint v2.16.0`.

- [ ] **Step 4: Add verification-only CI**

Run dependency restore, formatting check, `go test ./...`, and golangci-lint on pull requests and relevant branch pushes. Do not add registry, Cloud Run, or migration deployment jobs.

- [ ] **Step 5: Verify locally**

Run:

```bash
make fmt
make test
make lint
```

Expected: formatting produces no uncommitted diff; tests and lint pass.

- [ ] **Step 6: Commit**

```bash
git add .golangci.yml .github/workflows Dockerfile Makefile tests/infrastructure
git commit -m "ci: add pinned verification pipeline"
```

### Task 8: Add OpenSpec and AI Development Configuration

**Files:**
- Create: `openspec/specs/.gitkeep`
- Create: `AGENTS.md`
- Create: `.github/muse-instructions.md`
- Create: `.github/instructions/{go,migrations,templates,openspec}.instructions.md`
- Create: workflow prompt files under `.github/prompts/`
- Create: `.github/skills/goravel-development/SKILL.md`
- Create: `.vscode/settings.json`, `.vscode/extensions.json`, `.vscode/tasks.json`, `.vscode/launch.json`, `.vscode/mcp.json`
- Test: repository policy checks

**Interfaces:**
- Consumes: the final README policies and OpenSpec proposal.
- Produces: one-source project instructions for humans and AI tools, with no secret or production permissions.

- [ ] **Step 1: Write failing policy checks**

Add tests that assert `AGENTS.md` points to README/OpenSpec rules, Copilot guidance links to `AGENTS.md`, `.vscode/settings.json` enables agent instructions, MCP examples do not contain obvious tokens, and OpenSpec directories exist.

- [ ] **Step 2: Run the policy checks**

Run: `go test ./tests/infrastructure -run TestAIConfiguration -v`

Expected: FAIL until shared configuration files exist.

- [ ] **Step 3: Add the single source of truth**

Write `AGENTS.md` with project overview, exact stack, architecture, Make commands, OpenSpec workflow, commit/branch policy, scope exclusions, and human-only actions.

- [ ] **Step 4: Add Copilot path-specific guidance**

Add the Copilot entry file, path instructions, reusable workflow prompts, and the shared Goravel skill. Avoid duplicating the full `AGENTS.md` content.

- [ ] **Step 5: Add VS Code configuration**

Configure formatting, Go tooling, recommended extensions, common tasks, debugging, and environment-referenced local MCP examples. Default database MCP to read-only access.

- [ ] **Step 6: Run policy checks and a secret scan**

Run:

```bash
go test ./tests/infrastructure -run TestAIConfiguration -v
git grep -nE 'BEGIN (RSA|OPENSSH)|(?i)(api[_-]?key|secret)[[:space:]]*[:=][[:space:]]*[^$[:space:]]+' -- ':!README.md'
```

Expected: policy tests pass and the secret scan reports no matches.

- [ ] **Step 7: Commit**

```bash
git add AGENTS.md .github .vscode openspec/specs tests/infrastructure
git commit -m "docs(ai): configure openspec and copilot workflow"
```

### Task 9: Document and Verify the Fresh-Clone Experience

**Files:**
- Modify: `README.md`
- Modify: `openspec/changes/init-goravel-project/tasks.md`
- Test: clean environment manual/automated acceptance script

**Interfaces:**
- Consumes: every previous task.
- Produces: a proven Quick Start and completed first-stage acceptance evidence.

- [ ] **Step 1: Write the Quick Start from the actual commands**

Document prerequisites, `.env` creation, `make up`, health verification, migration, seed, test, lint, logs, shutdown, and the explicit reset warning. Do not document commands that have not been proven.

- [ ] **Step 2: Add troubleshooting for the likely infrastructure failures**

Cover port conflicts, stale volumes, unavailable Docker, failed test database health, and MariaDB compatibility-test failure. State that Redis must not be added as a workaround.

- [ ] **Step 3: Record first-run acceptance**

From a clean clone or fresh worktree, time the documented startup and record the elapsed time in the verification notes or task update.

- [ ] **Step 4: Run the complete acceptance sequence**

Run:

```bash
make up
curl --fail http://localhost:3000/health
make migrate
make migrate
make seed
make seed
make test
make lint
make down
```

Expected: all commands pass, `/health` returns HTTP 200, repeated setup does not fail, and startup completes within 10 minutes.

- [ ] **Step 5: Audit exclusions**

Run searches for Redis, Cloud Run deployment, production credentials, and business-domain migrations.

Expected: no prohibited infrastructure or feature is present; only approved documentation placeholders may mention future work.

- [ ] **Step 6: Update OpenSpec and task status**

Mark every completed task in the proposal, ensure the acceptance spec matches tested behavior, and record any variance as a follow-up proposal rather than changing requirements silently.

- [ ] **Step 7: Commit**

```bash
git add README.md openspec/changes/init-goravel-project/tasks.md
git commit -m "docs(foundation): document verified quick start"
```

## Final Verification Gate

Before requesting review:

- [ ] Run `make test`.
- [ ] Run `make lint`.
- [ ] Run `docker compose config`.
- [ ] Run migrations and seeds twice.
- [ ] Verify `/health` returns HTTP 200 with the database healthy.
- [ ] Stop the database and verify `/health` returns HTTP 503 with no secret details.
- [ ] Run the secret scan.
- [ ] Confirm no Redis, business table, auth flow, AdminLTE, theme, external integration, or Cloud Run deployment exists.
- [ ] Review the complete diff against the OpenSpec acceptance criteria.

