# 初始化 Goravel 專案實作計畫

> **語言註記：** 這些 OpenSpec/superpowers/AI 工作紀錄使用繁體中文；技術術語、版本、命令、API 與檔案路徑保留原文。

> **給 agentic workers：** 必要的 SUB-SKILL：使用 superpowers:executing-plans 逐項實作此計畫。步驟使用 checkbox（`- [ ]`）語法追蹤進度。

**目標：** 在不實作 commerce behavior 的前提下，建立可重現的 Goravel、MariaDB、test、quality-gate 與 AI-development foundation。

**架構：** 固定版本的 Goravel application 透過 Docker Compose 搭配 MariaDB 11.4 與隔離的 MariaDB test service 執行。Application 只公開 placeholder page 與感知資料庫狀態的 health endpoint；Make 提供在本機與 CI 使用的穩定 command contract。

**技術堆疊：** Goravel v1.18.1、Go 1.26.12 build image、MariaDB 11.4 LTS、`goravel/mysql`、Docker Compose、Make、golangci-lint v2.16.0、GitHub Actions、OpenSpec、VS Code/Copilot。

**規格：** `openspec/changes/init-goravel-project/{proposal.md,design.md,specs/project-foundation/spec.md}`

## 全域限制

- Goravel 固定為 v1.18.1；升級 Go 或 Goravel 需要未來的 large-change proposal。
- Build image 使用 Go 1.26.12，而 `go.mod` 保留 Goravel 要求的 Go 版本。
- Development 與 test databases 透過 `goravel/mysql` 使用 MariaDB 11.4 LTS。
- `DB_CONNECTION` 預設為 `mariadb`；`cloud_sql_mysql` 透過 environment 設定保留，但此變更不啟用或針對 production 測試。
- Cache、queue 與 session state 使用 MariaDB；禁止 Redis。
- 所有 Go、MariaDB、migration、seed、test、lint 與 formatting operations 都在 Docker 內執行；不支援 host-native Go/MariaDB execution。
- 此變更不包含 business-domain migration、authentication、AdminLTE、theme、external integration 或 Cloud Run deployment。
- 禁止 database foreign key constraints。
- Secrets、production credentials、personal data 與真實 MCP tokens 不得進入 version control。
- 每個支援的 routine command 都必須透過 `make` 執行。
- 所有新 behavior 均先使用 tests，且每項 task 以聚焦的 commit 結束。

## Review 重點

- Database 無法使用時：`/health` 回傳 503，且絕不揭露 connection details；由任務 5 涵蓋。
- 第二次 migration 或 seed 執行遇到既有 state 時：commands 成功結束且不產生 duplicates；由任務 4 涵蓋。
- Test setup 意外使用 development database 時：isolation assertions 在 tests 繼續前即失敗；由任務 3 涵蓋。
- MariaDB 接受 schema creation，卻拒絕後續功能（例如 JSON、cache/queue/session persistence 或 rollback）時：任務 4 的真實 integration cases 涵蓋每項 operation。
- CI 使用不同 linter 或 Go 版本卻顯示 green 時：任務 1 與 7 的 dependency 與 version assertions 會比較確切的 pinned values。

## 檔案地圖

Application 與 database：

- `main.go`, `bootstrap/app.go`, `routes/web.go`
- `config/database.go`, `config/cache.go`, `config/queue.go`, `config/session.go`
- `app/http/controllers/{home_controller.go,health_controller.go}`
- `app/services/health_service.go`
- `database/migrations/`, `database/seeders/`
- `tests/feature/`, `tests/integration/`, `tests/testutil/`

Local infrastructure：

- `compose.yaml`, `Dockerfile`, `.dockerignore`
- `docker/mariadb/init/`
- `.env.example`, `Makefile`

Quality 與 AI environment：

- `go.mod`, `go.sum`, `.golangci.yml`
- `.github/workflows/ci.yml`
- `AGENTS.md`, `.github/muse-instructions.md`
- `.github/instructions/*.instructions.md`
- `.github/prompts/*.prompt.md`
- `.github/skills/goravel-development/SKILL.md`
- `.vscode/{settings,extensions,tasks,launch,mcp}.json`
- `.gitignore`, `.gitattributes`, `.editorconfig`

文件：

- `README.md`

---

### 任務 1：初始化 Repository Baseline

**檔案：**
- 建立：`.gitignore`、`.gitattributes`、`.editorconfig`
- 建立：`go.mod`、`go.sum`、`main.go`
- 修改：`README.md`
- Test：repository script 或針對 pinned modules 的 CI assertion

**介面：**
- 輸入：已核准的 `init-goravel-project` design。
- 輸出：位於 `main` 的 Git repository，包含 `feat/init-goravel-project` branch 與固定版本的 Goravel module baseline。

- [ ] **步驟 1：在 scaffolding 前記錄 initial baseline**

在 repository root 初始化 Git、建立 `main`、提交既有 README 與已接受的 OpenSpec planning files，並建立 `feat/init-goravel-project`。保留所有既有內容。

- [ ] **步驟 2：驗證目前 baseline**

執行：`git status --short`

預期：baseline commit 後沒有 untracked 或 modified files，且 active branch 為 `feat/init-goravel-project`。

- [ ] **步驟 3：使用 Goravel v1.18.1 進行 scaffold**

使用官方 Goravel v1.18.1 scaffold command，選擇計畫所需的 framework default structure。不要加入 business packages 或 external services。

- [ ] **步驟 4：固定 module dependencies**

設定 `go.mod` 要求 Goravel v1.18.1，保留該 release 要求的 Go directive，並在 `go.sum` 固定 transitive dependencies。

- [ ] **步驟 5：新增 repository-wide exclusions**

忽略 `.env`、local database/media state、build output、IDE-private settings、coverage reports 與 credential files，同時讓 `.env.example` 與 shared VS Code configuration 保持可追蹤。

- [ ] **步驟 6：驗證 scaffold**

執行：`go test ./...`

預期：generated baseline 通過 PASS，且沒有 business-domain tests。

- [ ] **步驟 7：驗證確切 framework version**

執行：`go list -m github.com/goravel/framework`

預期：輸出識別為 `v1.18.1`。

- [ ] **步驟 8：Commit**

```bash
git add -A
git commit -m "feat(foundation): scaffold goravel application"
```

### 任務 2：加入容器化 Local Environment

**檔案：**
- 建立：`Dockerfile`、`.dockerignore`、`compose.yaml`
- 建立：`docker/mariadb/init/development.sql`
- 建立：`docker/mariadb/init/test.sql`
- 建立：`.env.example`
- Test：`tests/infrastructure/compose_test.go`

**介面：**
- 輸入：任務 1 的 application。
- 輸出：名為 `app`、`mariadb` 與 `mariadb-test` 的 services，以及隔離的 media bind mount 或 named volume。

- [ ] **步驟 1：撰寫會失敗的 Compose contract test**

建立 test 載入 `compose.yaml`，並驗證確切的 services `app`、`mariadb`、`mariadb-test`；MariaDB images 等於 `mariadb:11.4`；不存在 Redis；application 相依於兩個 databases；且 app build 使用 Go 1.26.12 Dockerfile stage。

- [ ] **步驟 2：執行會失敗的 test**

執行：`go test ./tests/infrastructure -run TestComposeContract -v`

預期：因 `compose.yaml` 不存在而 FAIL。

- [ ] **步驟 3：加入 multistage Dockerfile**

使用 `golang:1.26.12` 作為固定版本的 build stage，建置 Goravel executable，並只將 runtime requirements 複製到最小 final image。不要安裝 Redis。

- [ ] **步驟 4：加入 Compose services**

定義 development MariaDB service、獨立的 test MariaDB service、application、一個 local media mount、health checks，以及由 `.env.example` 所記載 variables 提供的明確 development/test credentials。

- [ ] **步驟 5：加入 idempotent database initialization**

為 development 與 test databases 建立 initialization scripts。Scripts 建立 service-specific databases 與 users，不建立 foreign key 或 business tables。

- [ ] **步驟 6：加入 environment template**

記錄 application、development database、test database、local storage、cache、queue、session 與 future provider placeholders。只使用安全的 example values。

- [ ] **步驟 7：驗證 contract test 與 rendered Compose model**

執行：

```bash
go test ./tests/infrastructure -run TestComposeContract -v
docker compose config
```

預期：PASS，且 rendered Compose configuration 有效。

- [ ] **步驟 8：啟動並檢查 infrastructure**

執行：`docker compose up -d mariadb mariadb-test`

預期：兩個 database services 都變為 healthy，且使用 MariaDB 11.4。

- [ ] **步驟 9：Commit**

```bash
git add Dockerfile .dockerignore compose.yaml docker .env.example tests/infrastructure
git commit -m "chore(dev): add reproducible docker environment"
```

### 任務 3：加入 Environment Configuration 與 Test Isolation

**檔案：**
- 建立：`config/database.go`、`config/cache.go`、`config/queue.go`、`config/session.go`
- 建立：`tests/testutil/database.go`、`tests/integration/test_environment_test.go`
- 修改：generated 的 Goravel bootstrap/config registration
- Test：`tests/integration/test_environment_test.go`

**介面：**
- 輸入：任務 2 的 Compose database service environment variables。
- 輸出：`testutil.OpenTestDatabase(t)`，以及 `DB_*`、`CACHE_DRIVER`、`QUEUE_CONNECTION` 與 `SESSION_DRIVER` 的 configuration keys。

- [ ] **步驟 1：撰寫會失敗的 test isolation case**

加入一個 test，讀取解析後的 test database name，並在它與 development database name 相同或未以 test-specific suffix 結尾時拒絕執行。

- [ ] **步驟 2：執行會失敗的 test**

執行：`go test ./tests/integration -run TestDatabaseIsolation -v`

預期：test-specific configuration 尚未接通前會 FAIL。

- [ ] **步驟 3：設定 development 與 test database connections**

將 `DB_*` 與 `DB_TEST_*` environment values 對應至 Goravel configuration。將 cache、queue 與 session drivers 預設為 database-backed modes。

- [ ] **步驟 4：加入 test database helpers**

實作 `OpenTestDatabase(t testing.TB)`，只使用 test connection、驗證 isolation，並提供 cleanup path，以截斷 test tables 而不碰觸 development state。

- [ ] **步驟 5：驗證 isolation**

執行：`go test ./tests/integration -run TestDatabaseIsolation -v`

預期：PASS；test 證明 database names 不同。

- [ ] **步驟 6：Commit**

```bash
git add config bootstrap tests/testutil tests/integration
git commit -m "test(database): isolate integration environment"
```

### 任務 4：證明 MariaDB Compatibility 與 Idempotent Setup

**檔案：**
- 建立：`database/migrations/` 下的 infrastructure compatibility migrations
- 建立：`database/seeders/` 下的 repeatable seed registration
- 建立：`tests/integration/mariadb_compatibility_test.go`
- Test：`tests/integration/mariadb_compatibility_test.go`

**介面：**
- 輸入：任務 3 的 `testutil.OpenTestDatabase(t)`。
- 輸出：infrastructure schemas 的 migration 與 seed commands，並驗證 JSON、cache/queue/session、rollback 與 uniqueness 行為。

- [ ] **步驟 1：撰寫會失敗的 compatibility tests**

加入名為 `TestMigrationsAreIdempotent`、`TestJSONRoundTrip`、`TestCacheQueueAndSessionTables`、`TestTransactionRollback` 與 `TestUniqueConstraintError` 的獨立 tests。每個 test 都必須針對 real test MariaDB service 執行。

- [ ] **步驟 2：執行 tests 以確認失敗**

執行：`go test ./tests/integration -run 'Test(Migration|JSON|Cache|Transaction|Unique)' -v`

預期：因 infrastructure migrations 與 schemas 尚不存在而 FAIL。

- [ ] **步驟 3：加入最小 infrastructure migrations**

只加入 cache、jobs、sessions 與 temporary JSON/uniqueness compatibility fixture 所需的 schema。不要加入 member、order、product、inventory 或其他 domain tables。

- [ ] **步驟 4：加入 repeatable infrastructure seed logic**

將 initial seed set 註冊為可執行的 no-op。不要建立虛構的 business data；後續 proposals 使用 stable natural keys 加入各自的 idempotent seeders。

- [ ] **步驟 5：實作最小 test fixtures**

透過 Goravel 的 MySQL driver 插入並查詢 representative data。使用實際的 transaction rollback 與 unique constraint conflict。

- [ ] **步驟 6：執行 compatibility tests**

執行：`go test ./tests/integration -run 'Test(Migration|JSON|Cache|Transaction|Unique)' -v`

預期：針對 MariaDB 11.4 通過 PASS。

- [ ] **步驟 7：在 test process 外驗證重複 setup**

針對 clean development database 執行 migration 與 seed 各兩次。

預期：四個 commands 都以零結束，且第二次執行不建立 duplicate infrastructure rows。

- [ ] **步驟 8：Commit**

```bash
git add database tests/integration
git commit -m "test(database): prove mariadb compatibility"
```

### 任務 5：加入 Placeholder 與 Health Endpoints

**檔案：**
- 建立：`app/http/controllers/home_controller.go`
- 建立：`app/http/controllers/health_controller.go`
- 建立：`app/services/health_service.go`
- 建立：`routes/web.go`
- 建立：`tests/feature/home_test.go`
- 建立：`tests/feature/health_test.go`
- Test：`tests/feature/`

**介面：**
- 輸入：`testutil.OpenTestDatabase(t)` 與 Goravel route registration。
- 輸出：`GET /`、`GET /health` 與 `HealthService.Check(ctx) error`。

- [ ] **步驟 1：撰寫會失敗的 root test**

驗證 `GET /` 回傳 HTTP 200、HTML content type 與 ShopYou placeholder copy。

- [ ] **步驟 2：撰寫會失敗的 healthy database test**

驗證 `GET /health` 回傳 HTTP 200，JSON body 的 `status` 與 `database` 均等於 `ok`。

- [ ] **步驟 3：撰寫會失敗的 unavailable database test**

注入 database check 會回傳 error 的 health service。驗證 HTTP 503、`status` 等於 `unhealthy`、`database` 等於 `error`，且 secret error text 不出現。

- [ ] **步驟 4：執行 feature tests 以確認失敗**

執行：`go test ./tests/feature -run 'Test(Home|Health)' -v`

預期：因 routes、controllers 與 services 尚未實作而 FAIL。

- [ ] **步驟 5：實作 health contract**

加入 `HealthService.Check(ctx context.Context) error`，只 ping 已設定的 application database。不揭露任何 query 或 connection details。

- [ ] **步驟 6：實作 routes 與 controllers**

註冊 `/` 與 `/health`；為 `/` render 最小型 HTML placeholder；將 health success 與 failure 對應至確切的 JSON contract。

- [ ] **步驟 7：執行 feature tests**

執行：`go test ./tests/feature -v`

預期：三種 response cases 全部通過 PASS。

- [ ] **步驟 8：Commit**

```bash
git add app routes tests/feature
git commit -m "feat(foundation): add health and placeholder endpoints"
```

### 任務 6：加入 Make Command Contract

**檔案：**
- 建立：`Makefile`
- Test：Make target inspection 或 integration shell test
- 修改：`README.md`

**介面：**
- 輸入：任務 1-5 的 Compose services、application commands 與 tests。
- 輸出：已核准的 target names 與一致的 exit statuses。

- [ ] **步驟 1：撰寫會失敗的 command-contract test**

驗證 Makefile 定義 `up`、`down`、`restart`、`logs`、`migrate`、`seed`、`test`、`lint`、`fmt`、`shell` 與 `reset`；並驗證 `reset` 是唯一具有 destructive confirmation 的 target。

- [ ] **步驟 2：執行 contract test**

執行：`go test ./tests/infrastructure -run TestMakeTargets -v`

預期：因 `Makefile` 不存在而 FAIL。

- [ ] **步驟 3：實作 non-destructive Make targets**

使用 Docker Compose 執行 application commands，並讓每個 target 傳遞 failures。`fmt` 必須執行 `gofmt`；`lint` 必須呼叫固定版本的 lint command。

- [ ] **步驟 4：安全地實作 reset**

移除 development volumes 前，要求 literal confirmation token 或 interactive confirmation。不得允許單純的 `make reset` 在沒有提示的情況下刪除資料。

- [ ] **步驟 5：驗證 commands**

執行：

```bash
make up
make migrate
make seed
make test
make logs
make down
```

預期：每個 command 依序以零結束，且 application 在啟動後仍可連線。

- [ ] **步驟 6：Commit**

```bash
git add Makefile README.md tests/infrastructure
git commit -m "chore(dev): standardize project commands"
```

### 任務 7：固定 Formatting、Linting 與 CI

**檔案：**
- 建立：`.golangci.yml`
- 建立：`.github/workflows/ci.yml`
- 修改：`Dockerfile`、`Makefile`
- Test：`tests/infrastructure` 中的 lint/version assertion

**介面：**
- 輸入：任務 6 可運作的 test command。
- 輸出：使用相同 Go 與 golangci-lint versions 的 local 與 CI commands。

- [ ] **步驟 1：撰寫會失敗的 version-pinning test**

驗證 `.golangci.yml`、Dockerfile、Makefile 與 CI 都參照已核准的確切 versions，且 CI 不包含 deploy job。

- [ ] **步驟 2：執行 pinning test**

執行：`go test ./tests/infrastructure -run TestToolchainPins -v`

預期：pinning files 加入前會 FAIL。

- [ ] **步驟 3：設定 gofmt 與 golangci-lint**

加入適用於 Goravel Go code 的 `.golangci.yml`。讓 local lint target 確切安裝或呼叫 `golangci-lint v2.16.0`。

- [ ] **步驟 4：加入僅 verification 的 CI**

在 pull requests 與相關 branch pushes 上執行 dependency restore、formatting check、`go test ./...` 與 golangci-lint。不要加入 registry、Cloud Run 或 migration deployment jobs。

- [ ] **步驟 5：在 local 驗證**

執行：

```bash
make fmt
make test
make lint
```

預期：formatting 不產生 uncommitted diff；tests 與 lint 通過。

- [ ] **步驟 6：Commit**

```bash
git add .golangci.yml .github/workflows Dockerfile Makefile tests/infrastructure
git commit -m "ci: add pinned verification pipeline"
```

### 任務 8：加入 OpenSpec 與 AI Development Configuration

**檔案：**
- 建立：`openspec/specs/.gitkeep`
- 建立：`AGENTS.md`
- 建立：`.github/muse-instructions.md`
- 建立：`.github/instructions/{go,migrations,templates,openspec}.instructions.md`
- 建立：`.github/prompts/` 下的 workflow prompt files
- 建立：`.github/skills/goravel-development/SKILL.md`
- 建立：`.vscode/settings.json`、`.vscode/extensions.json`、`.vscode/tasks.json`、`.vscode/launch.json`、`.vscode/mcp.json`
- Test：repository policy checks

**介面：**
- 輸入：final README policies 與 OpenSpec proposal。
- 輸出：供 humans 與 AI tools 使用的 single-source project instructions，不包含 secret 或 production permissions。

- [ ] **步驟 1：撰寫會失敗的 policy checks**

加入 tests，驗證 `AGENTS.md` 指向 README/OpenSpec rules、Copilot guidance 連結至 `AGENTS.md`、`.vscode/settings.json` 啟用 agent instructions、MCP examples 不包含明顯的 tokens，且 OpenSpec directories 存在。

- [ ] **步驟 2：執行 policy checks**

執行：`go test ./tests/infrastructure -run TestAIConfiguration -v`

預期：shared configuration files 存在前會 FAIL。

- [ ] **步驟 3：加入 single source of truth**

撰寫 `AGENTS.md`，包含 project overview、確切 stack、architecture、Make commands、OpenSpec workflow、commit/branch policy、scope exclusions 與 human-only actions。

- [ ] **步驟 4：加入 Copilot path-specific guidance**

加入 Copilot entry file、path instructions、reusable workflow prompts 與 shared Goravel skill。避免重複完整的 `AGENTS.md` 內容。

- [ ] **步驟 5：加入 VS Code configuration**

設定 formatting、Go tooling、recommended extensions、common tasks、debugging 與以 environment references 表示的 local MCP examples。將 database MCP 預設為 read-only access。

- [ ] **步驟 6：執行 policy checks 與 secret scan**

執行：

```bash
go test ./tests/infrastructure -run TestAIConfiguration -v
git grep -nE 'BEGIN (RSA|OPENSSH)|(?i)(api[_-]?key|secret)[[:space:]]*[:=][[:space:]]*[^$[:space:]]+' -- ':!README.md'
```

預期：policy tests 通過，且 secret scan 未回報任何 matches。

- [ ] **步驟 7：Commit**

```bash
git add AGENTS.md .github .vscode openspec/specs tests/infrastructure
git commit -m "docs(ai): configure openspec and copilot workflow"
```

### 任務 9：記錄並驗證 Fresh-Clone Experience

**檔案：**
- 修改：`README.md`
- 修改：`openspec/changes/init-goravel-project/tasks.md`
- Test：clean environment manual/automated acceptance script

**介面：**
- 輸入：前述所有 tasks。
- 輸出：已證明的 Quick Start，以及完整的 first-stage acceptance evidence。

- [ ] **步驟 1：依照實際 commands 撰寫 Quick Start**

記錄 prerequisites、`.env` creation、`make up`、health verification、migration、seed、test、lint、logs、shutdown 與明確的 reset warning。不要記錄尚未證明的 commands。

- [ ] **步驟 2：加入可能 infrastructure failures 的 troubleshooting**

涵蓋 port conflicts、stale volumes、unavailable Docker、failed test database health 與 MariaDB compatibility-test failure。說明不得將加入 Redis 作為 workaround。

- [ ] **步驟 3：記錄 first-run acceptance**

從 clean clone 或 fresh worktree 計時已記錄的 startup，並在 verification notes 或 task update 中記錄 elapsed time。

- [ ] **步驟 4：執行完整 acceptance sequence**

執行：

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

預期：所有 commands 通過、`/health` 回傳 HTTP 200、repeated setup 不失敗，且 startup 在 10 分鐘內完成。

- [ ] **步驟 5：Audit exclusions**

搜尋 Redis、Cloud Run deployment、production credentials 與 business-domain migrations。

預期：不存在禁止的 infrastructure 或 feature；只有已核准的 documentation placeholders 可以提及 future work。

- [ ] **步驟 6：更新 OpenSpec 與 task status**

在 proposal 中標記每個已完成的 task，確保 acceptance spec 符合 tested behavior，並將任何 variance 記錄為 follow-up proposal，而不是悄悄變更 requirements。

- [ ] **步驟 7：Commit**

```bash
git add README.md openspec/changes/init-goravel-project/tasks.md
git commit -m "docs(foundation): document verified quick start"
```

## 最終驗證 Gate

在要求 review 前：

- [ ] 執行 `make test`。
- [ ] 執行 `make lint`。
- [ ] 執行 `docker compose config`。
- [ ] 執行 migrations 與 seeds 各兩次。
- [ ] 驗證 `/health` 在 database healthy 時回傳 HTTP 200。
- [ ] 停止 database，並驗證 `/health` 回傳 HTTP 503 且沒有 secret details。
- [ ] 執行 secret scan。
- [ ] 確認不存在 Redis、business table、auth flow、AdminLTE、theme、external integration 或 Cloud Run deployment。
- [ ] 依照 OpenSpec acceptance criteria review 完整 diff。

