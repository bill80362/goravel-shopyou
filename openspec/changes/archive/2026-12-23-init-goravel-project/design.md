# 初始化 Goravel 專案設計

> **語言註記：** 這些 OpenSpec/superpowers/AI 工作紀錄使用繁體中文；技術術語、版本、命令、API 與檔案路徑保留原文。

## 背景

此 repository 目前只有 product requirements。在開始 feature 工作前，必須先建立 Goravel、MariaDB 11.4、local container orchestration、固定版本的 tooling、OpenSpec 與 Copilot guidance。第一項變更必須證明所選 stack 可用，同時不得過早定義 commerce behavior。

## 目的

建立可重現、可測試的 application foundation，使其對應預定的 production database family，並讓後續每份 proposal 都沿用相同的 commands、checks 與 repository rules。

## 目標

- 從 fresh clone 重現完整的 local environment。
- 讓 application、development database 與 test database 彼此隔離。
- 在自動化 infrastructure tests 中偵測 MariaDB 的不相容情況。
- 透過 `make` 提供單一 command interface。
- 在實作 feature 前建立對 AI 操作安全的 repository 邊界。

## 非目標

- 實作任何 storefront 或 administrative user journey。
- 選定 commerce tables 或 state-machine structures。
- 新增 UI framework 或 theme。
- 準備 production deployment。

## 應避免的目標

- 要求開發者了解 container 內部機制才能執行常用工作。
- 讓 local tooling versions 與 CI 不一致。
- 直接把 application-specific 設定放進 Compose 或程式碼。
- 以 mock 的 database tests 掩蓋 MariaDB 相容性失敗。

## 限制

- Goravel 固定為 v1.18.1。
- Build image 使用 Go 1.26.12；module `go` directive 保留 Goravel 要求的版本。
- Database services 使用 MariaDB 11.4 LTS 與 `goravel/mysql`。
- 未來的 business migrations 不加入 foreign key constraints。
- 此變更不允許 Redis。
- 以資料庫為基礎的 cache、queue 與 session storage 是唯一支援的 local modes。
- Queue jobs 連同 state 與 retry metadata 儲存在 MariaDB。
- Sensitive values 不進入 version control。
- 此變更中的 GitHub Actions 只負責 verification，不進行 deploy。
- 第一項變更不建立 business-domain tables。

## 已評估方案

### 1. 完全容器化的 local workflow

Docker Compose 執行 Goravel app、development MariaDB、test MariaDB 與 local media volume。Make 封裝所有 developer 與 CI-equivalent operations。

優點：

- 最符合 reproducibility 與 version-pinning requirements。
- 每位開發者都使用相同 Linux 與 database environment。
- 單一可複製 workflow 同時支援 onboarding 與 CI debugging。

取捨：

- Rebuilds 比 native Go binary 慢。
- IDE debugging 需要少量 container 設定。

### 2. Host Go 搭配容器化 MariaDB

Go 直接在 host 執行，只有 MariaDB 在 Compose 中執行。

優點：

- Go rebuilds 較快，debugger attachment 較簡單。

取捨：

- 不同開發者的 Go 與 OS environment 可能產生偏差。
- 無法滿足 README 中透過 Docker Compose 提供 Goravel 的要求。

### 3. Devcontainer-first workflow

VS Code Dev Containers 負責 application toolchain，database 則維持在 Compose 中。

優點：

- 良好的 editor integration 與 onboarding。

取捨：

- 在 base project 存在前就增加 editor-specific requirement。
- 重複 Docker Compose 的責任，卻未增加 first-stage functionality。

### 決策

採用方案 1，也就是完全容器化的 workflow。它直接符合已核准的 README requirements，並為後續 proposals 提供穩定的 execution contract。方案 2 會削弱 reproducibility，方案 3 則增加可避免的 tooling complexity。

若真實 MariaDB compatibility suite 無法在固定的 Goravel v1.18.1、Go 1.26.12 與 `goravel/mysql` stack 上通過，實作必須停在 compatibility gate。必須記錄失敗證據，並在程式碼依賴 driver 或 framework workaround 前，透過新的或更新後的 large-change proposal 解決。要評估的 fallback 是 MySQL，不是 Redis 或 application-level emulation。

## 架構

```text
Developer
  -> Makefile
       -> Docker Compose
            -> app (Goravel)
                 -> MariaDB development
                 -> MariaDB test
                 -> local media directory

GitHub Actions
  -> 固定版本的 Go toolchain
  -> golangci-lint v2.16.0
  -> go test ./...
```

應用程式使用 environment-driven 設定，只公開 infrastructure health 與 placeholder root page。Database 相容性透過針對 test MariaDB service 的真實 integration tests 證明，不使用 mocks。

## 檔案責任

### Application

- `main.go`：process entry point。
- `bootstrap/app.go`：Goravel application 建構與 registration。
- `routes/web.go`：root 與 health route registration。
- `app/http/controllers/home_controller.go`：最小型 SSR placeholder response。
- `app/http/controllers/health_controller.go`：使用 database connectivity service 的 health response。
- `app/services/health_service.go`：供 controller 使用的精簡 database ping contract。
- `config/*.go`：typed、environment-driven Goravel 設定。
- `database/migrations/`：infrastructure compatibility migrations 與未來 migration 位置。
- `database/seeders/`：可重複執行的 infrastructure seed registration。
- `tests/feature/`：HTTP smoke tests。
- `tests/integration/`：真實 MariaDB 相容性 tests。

### Infrastructure

- `Dockerfile`：固定版本、近似 production 的 Go build 與 runtime stages。
- `compose.yaml`：app、MariaDB development、MariaDB test 與 local media services。
- `docker/mariadb/init/`：各 container 的 database initialization。
- `.dockerignore`：build-context exclusions。
- `.env.example`：所有支援的 local placeholders，不含 secrets。
- `Makefile`：公開 command interface。

### 品質與 repository policy

- `.golangci.yml`：固定版本相容的 lint policy。
- `.github/workflows/ci.yml`：test 與 lint quality gate。
- `AGENTS.md`：跨工具的 project rules。
- `.github/muse-instructions.md`：參照 `AGENTS.md` 的 Copilot-specific entry point。
- `.github/instructions/`：依路徑套用的 Go、migration、template 與 OpenSpec rules。
- `.github/prompts/`：proposal/apply/review workflow prompts。
- `.github/skills/goravel-development/SKILL.md`：共用的 Goravel project skill。
- `.vscode/`：共用 settings、recommendations、tasks、launch 設定與 MCP placeholders。
- `.gitignore`、`.gitattributes` 與 `.editorconfig`：repository hygiene。

## Database 策略

Development 與 test databases 是彼此分離的 MariaDB 11.4 containers。Development service 在一般啟動間保持穩定，只能由明確的 destructive Make target 重設。Test service 可使用 temporary table/data location，並在 integration tests 前重設。

Application code 透過 `DB_CONNECTION` 選擇作用中的 MySQL-compatible connection。此基礎預設使用 `mariadb`，並預先註冊 `cloud_sql_mysql` connection，從 environment 讀取 Cloud SQL for MySQL host/port/database/credential 或 DSN placeholders。此 proposal 不啟用任何 Cloud SQL client、network path 或 production migration。未來的大型變更 proposal 必須先驗證 Private IP 或 Unix socket connectivity、authentication、IAM、migrations、data migration、rollback、backups 與 monitoring，才能把 production `DB_CONNECTION` 改成 `cloud_sql_mysql`。

相容性 tests 必須證明：

1. Migrations 可以套用與 rollback，且不發生錯誤。
2. JSON values 可經過 database round trip 保持不變。
3. Cache、jobs 與 session schemas 可建立與查詢。
4. Transaction rollback 會還原兩項變更，且不留下 partial state。
5. Driver 會回報具有代表性的 uniqueness conflict。

此變更不包含 business records 或 domain migrations。Infrastructure schema names 保留供後續 proposals 使用。Initial seed registry 可執行但不包含 business data：它證明 Seeder path 已註冊且可重複執行，同時不虛構 products、users、settings 或其他 domain records。後續 proposals 會各自加入 idempotent seeders。

## Health Contract

`GET /health` 回傳：

```json
{
  "status": "ok",
  "database": "ok"
}
```

Database ping 成功時 status 為 `200`。若 database ping 失敗，則回傳 status `503`、`status: "unhealthy"` 與 `database: "error"`，且不洩漏 connection details。此 response 必須維持適用於後續 Cloud Run health checks。

## Local Command Contract

Host machine 不直接執行 Go 或 MariaDB。Docker Compose 是唯一支援的 local runtime，所有支援的 commands 都必須透過 `make` 執行：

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

`make reset` 必須說明其 destructive 行為，並要求明確的 confirmation mechanism。其他 commands 必須是 non-destructive。

Host prerequisites 僅限支援 Compose 的 Docker 與 `make`。Go formatting、tests、linting、migrations、seeds、application startup 與 database access 都必須在 containers 內執行，避免 local dependency versions 與 CI 漂移。

## 安全性與 AI 邊界

- `.env` 絕不提交。
- `.env.example` 只包含名稱與安全的 placeholders。
- MCP settings 只包含 placeholder commands 與 environment references。
- 若設定 Database MCP access，必須是 read-only，且只能指向 local development 或 test databases。
- Repository AI 設定不接受 production credentials、module-setting password、payment details 或 customer data。
- Merge、production deployment 與 paid-module authorization 需要人工執行。

## 測試策略

- Unit/feature tests 涵蓋 root 與 health response 行為。
- Integration tests 使用真實 MariaDB 11.4 test service。
- Compose 設定透過 repository test 或 CI shell step 檢查。
- Migration/seed idempotency 在同一個 clean environment 中執行兩次驗證。
- Tests 不得跳過 MariaDB failures。
- 既有的 no-Redis 與 no-business-table 限制透過 infrastructure tests 或 CI checks 驗證。

## 留給實作者決定的事項

- 確切的 Goravel starter command 與生成的 baseline 檔案，只要能產生 Goravel v1.18.1。
- Controllers 與 health service 之間的 internal dependency wiring，只要保留已記錄的 route contract。
- Docker layer layout 與 cache 選擇，只要 pinned versions 與 required services 維持不變。
- 確切的 test helper 名稱，只要 test setup 建立隔離的 MariaDB test schema。

## 完成定義

只有在 `tasks.md` 的所有 tasks 都已勾選、plan 的 verification commands 皆已通過、OpenSpec specs 符合實作，且已在 clean environment 證明 Quick Start 後，此 proposal 才算完成。

