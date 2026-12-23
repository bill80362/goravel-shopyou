# Add Admin Authentication Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 建立單一超級管理員的帳號、憑證、Session、登入鎖定、稽核、主機命令與最小管理員 HTTP 邊界。

**Architecture:** 管理員資料完全獨立於會員，使用四張 MariaDB table、獨立 service/repository、獨立 middleware 與主機 Artisan 命令。核心 mutation 使用 transaction；Session、rate limit 與 audit 不與會員資料共享。

**Tech Stack:** Goravel v1.18.1、Go、MariaDB 11.4、Docker Compose、Goravel Hash/Session facades、`make fmt/test/lint/migrate/up/seed/shell`。

**Spec:** [OpenSpec proposal](/Users/chenjunwei/Desktop/laravel_dev/goravel-shopyou/openspec/changes/add-admin-auth/proposal.md)、[design](/Users/chenjunwei/Desktop/laravel_dev/goravel-shopyou/openspec/changes/add-admin-auth/design.md)、[spec](/Users/chenjunwei/Desktop/laravel_dev/goravel-shopyou/openspec/changes/add-admin-auth/specs/admin-authentication/spec.md)、[tasks](/Users/chenjunwei/Desktop/laravel_dev/goravel-shopyou/openspec/changes/add-admin-auth/tasks.md)

## Global Constraints

- 所有 Go、MariaDB 與測試命令只透過 Make/Docker 執行，不在主機直接執行 `go` 或資料庫 CLI。
- 管理員密碼至少 8 碼且同時包含英文字母與數字；帳號 trim 後轉小寫。
- 預設管理員閒置 expiry 為 30 分鐘，不提供 remember-me。
- 預設登入失敗上限為 10 次、鎖定 15 分鐘，成功登入清除失敗。
- 四張 admin table 不使用 foreign keys；測試只清理 `mariadb-test`。
- 不寫入預設帳號／密碼、不加入 Seed、不提供公開 Web 密碼重設。
- 密碼、雜湊、Session ID、cookie、CSRF token 不得出現在 HTTP response、command output、一般 log 或 audit metadata。

## Review Focus

- 帳號大小寫與空白正規化：由 Task 1 的 model unit test 鎖定。
- 密碼規則、空密碼與無英數字組合：由 Task 1 的 password test 鎖定。
- 併發建立與交易 rollback：由 Task 2 的 MariaDB integration tests 鎖定。
- 錯誤帳號／密碼回應一致且鎖定期間正確密碼仍拒絕：由 Task 3 鎖定。
- 過期、撤銷、會員 Session 與 handler 不執行：由 Task 4 鎖定。
- Hidden prompt、operator identity 與 secret exposure：由 Task 5 鎖定。
- Seed 無憑證、環境預設值與既有 routes 不回歸：由 Task 6 與 Task 7 鎖定。

---

### Task 1: 完成 Admin 帳號與密碼單元測試（對應 1.1）

**Files:**
- Create: `app/models/admin_test.go`
- Create: `app/services/admin_password_test.go`
- Modify: `app/models/admin.go`
- Modify: `app/services/admin_password.go`

**Interfaces:**
- Produces: `func NormalizeAdminAccount(value string) string`
- Produces: `var ErrInvalidAdminPassword error`
- Produces: `func ValidateAdminPassword(password string) error`

- [ ] **Step 1: 確認新增 tests 已存在且描述精準。**
  Tests 已覆蓋 trim／大小寫、空白帳號、有效密碼、短密碼、純字母與純數字密碼。

- [ ] **Step 2: 執行 `make test`，確認因缺少 `NormalizeAdminAccount`／`ValidateAdminPassword` 先失敗。**
  Run: `make test`
  Expected: 新增 tests FAIL，且不是資料庫或環境故障。

- [ ] **Step 3: 實作 `NormalizeAdminAccount` 與 `ValidateAdminPassword`。**
  帳號使用 `strings.TrimSpace` + `strings.ToLower`。
  密碼使用 rune 長度至少 8，並同時包含英文字母與 ASCII 或 Unicode 數字規則由既有 member validator 模式決定，實作不得接受空白或缺字元組合。

- [ ] **Step 4: 執行 `make test`，確認新增 unit tests 通過。**

- [ ] **Step 5: 回寫 OpenSpec Task 1.1 為 `[x]`。**

### Task 2: 建立管理員 migration integration tests（對應 1.2）

**Files:**
- Create: `tests/integration/admin_schema_test.go`
- Create: `tests/integration/admin_concurrency_test.go`（若併發已分成 1.5，可與本 task 分離）

- [ ] **Step 1: 新增 schema test，確認四表存在及必要欄位、unique index、一般 index。**
- [ ] **Step 2: 新增 migration rollback/reapply test。**
- [ ] **Step 3: 新增 test，確認 `information_schema` 中四表沒有 foreign key constraints。**
- [ ] **Step 4: 執行 `make test`，確認 tests 先因缺少四張 table 失敗。**
- [ ] **Step 5: 回寫 OpenSpec Task 1.2 為 `[x]`。**

### Task 3: 實作 idempotent 管理員 migration（對應 1.3）

**Files:**
- Create: `database/migrations/20261223000000_create_admin_auth_tables.go`
- Modify: `bootstrap/migrations.go`（若 migration registry 需要）。

- [ ] **Step 1: 建立 `admins`、`admin_sessions`、`admin_rate_limits`、`admin_security_events`。**
- [ ] **Step 2: `admins.account` 建立 unique index；Session 建立 session ID unique 與 admin ID index；rate limit 建立 key hash unique；security event 建立 event／occurred index。**
- [ ] **Step 3: migration Up 可重跑，Down 依相反順序刪除。**
- [ ] **Step 4: 執行 migration integration tests。**
- [ ] **Step 5: 執行 `make migrate` 重跑一次，確認 Up 重複不失敗。**
- [ ] **Step 6: 回寫 OpenSpec Task 1.3 為 `[x]`。**

### Task 4: 建立 models、repositories 與 deterministic cleanup（對應 1.4、1.5）

**Files:**
- Create: `app/models/admin.go`
- Create: `app/repositories/admin_repository.go`
- Create: `app/repositories/admin_session_repository.go`
- Create: `app/repositories/admin_rate_limit_repository.go`
- Create: `app/repositories/admin_security_event_repository.go`
- Create: `tests/testutil/admin.go`
- Create: `tests/integration/admin_repository_test.go`
- Create: `tests/integration/admin_concurrency_test.go`

**Interfaces:**
- Produces: `Admin`, `AdminSession`, `AdminRateLimit`, `AdminSecurityEvent` structs with `db` tags.
- Produces: repositories exposing create/find/update/revoke/query operations.
- Enforces: `admins.account` unique constraint and transaction-backed single-admin invariant.

- [ ] **Step 1: 新增 repository tests，涵蓋一般 CRUD、唯一帳號、並發建立及 cleanup。**
- [ ] **Step 2: 執行 tests 確認 models/repositories 缺失時先失敗。**
- [ ] **Step 3: 實作 model structs、repositories 與 cleanup helpers。**
- [ ] **Step 4: 執行 integration tests，確認只有測試資料被清除。**
- [ ] **Step 5: 回寫 OpenSpec Tasks 1.4、1.5 為 `[x]`。**

### Task 5: 實作 Admin credentials、rate limiter 與 security events（對應 2.1–2.4）

**Files:**
- Create: `app/services/admin_rate_limiter.go`
- Create: `app/services/admin_security_event_service.go`
- Create: `app/services/admin_credentials_service.go`
- Create: `app/services/admin_credentials_service_test.go`
- Create: `tests/integration/admin_rate_limiter_test.go`
- Create: `tests/integration/admin_security_event_service_test.go`

**Interfaces:**
- `AdminRateLimiter.CheckAndIncrement(normalizedAccount, clientIP) (lockedUntil *time.Time, err error)`
- `AdminRateLimiter.Clear(normalizedAccount, clientIP) error`
- `AdminCredentialsService.Login(account, password, clientIP) (*models.Admin, error)`
- `ErrInvalidAdminCredentials` 使用同一無差別錯誤。

- [ ] **Step 1: 新增 unit/integration tests，鎖定正確／錯誤／鎖定／成功清除行為。**
- [ ] **Step 2: 執行 `make test` 確認新增 tests 先失敗。**
- [ ] **Step 3: 實作獨立 `admin-login:<account>:<ip>` SHA-256 keyspace。**
- [ ] **Step 4: 實作 security event repository/service；metadata 使用白名單 JSON，不寫敏感欄位。**
- [ ] **Step 5: 實作 credentials service，錯誤帳號與密碼都回傳同一錯誤。**
- [ ] **Step 6: 執行 service／integration tests，確認失敗計數、鎖定與敏感資料保護。**
- [ ] **Step 7: 回寫 OpenSpec Tasks 2.1–2.4 為 `[x]`。**

### Task 6: 實作建立、重設、unlock 與 transaction rollback（對應 2.5–2.7）

**Files:**
- Create: `app/services/admin_maintenance_service.go`
- Create: `tests/integration/admin_maintenance_service_test.go`
- Create: `tests/integration/admin_unlock_service_test.go`

**Interfaces:**
- `CreateAdmin(account, password, actorID string) (*models.Admin, error)`
- `ResetPassword(account, password, actorID string) error`
- `Unlock(account, actorID string) error`
- 所有 mutation 包含 hash、session revoke、security event 的 transaction。

- [ ] **Step 1: 新增建立、重設、Session 撤銷、並發、audit rollback integration tests。**
- [ ] **Step 2: 執行 `make test` 確認 tests 先因缺少 maintenance service 失敗。**
- [ ] **Step 3: 實作唯一建立與密碼重設 transaction；audit 失敗使整筆 rollback。**
- [ ] **Step 4: 實作 unlock，只清理現行 admin account 的獨立 admin-login keyspace。**
- [ ] **Step 5: 執行 integration tests。**
- [ ] **Step 6: 回寫 OpenSpec Tasks 2.5–2.7 為 `[x]`。**

### Task 7: 實作 Admin Session service與middleware（對應 3.1–3.4）

**Files:**
- Create: `app/services/admin_session_service.go`
- Create: `app/http/middleware/admin_session_middleware.go`
- Create: `app/http/middleware/admin_guest_middleware.go`
- Create: `app/services/admin_session_service_test.go`
- Create: `tests/feature/admin_middleware_test.go`

**Interfaces:**
- `NewAdminSessionService(repository, clock, idleMinutes)`
- `Create(adminID, sessionID)`, `Validate(sessionID)`, `Touch(sessionID)`, `Revoke(sessionID)`, `RevokeAll(adminID)`
- Middleware names: `admin:session`, `admin:guest`.

- [ ] **Step 1: 新增 30 分鐘 sliding expiry、Touch、過期、撤銷與會員 Session 拒絕 tests。**
- [ ] **Step 2: 執行 `make test` 確認 tests 先失敗。**
- [ ] **Step 3: 實作可注入 clock 的 session service/repository。**
- [ ] **Step 4: 實作 middleware；有效請求更新 last activity／expiry；無效請求不執行 handler。**
- [ ] **Step 5: 執行 unit/feature tests。**
- [ ] **Step 6: 回寫 OpenSpec Tasks 3.1–3.4 為 `[x]`。**

### Task 8: 實作 Admin HTTP controllers、routes 與模板（對應 3.5–3.7）

**Files:**
- Create: `app/http/controllers/admin_auth_page_controller.go`
- Create: `app/http/controllers/admin_auth_controller.go`
- Create: `app/http/controllers/admin_status_controller.go`
- Create: `resources/views/admin/login.tmpl`
- Create: `resources/views/admin/status.tmpl`
- Modify: `routes/web.go`
- Create: `tests/feature/admin_auth_test.go`

- [ ] **Step 1: 新增登入頁、POST login、logout、status、CSRF、一般化錯誤與 session fixation feature tests。**
- [ ] **Step 2: 執行 `make test` 確認新增 tests 先失敗。**
- [ ] **Step 3: 實作 controller；成功登入先 `Regenerate(true)`，再建立 admin session metadata，最後寫入 `admin_id`。**
- [ ] **Step 4: 註冊 `/admin/login`、`POST /admin/login`、`POST /admin/logout`、`/admin/status`；guest 已登入導向 status。**
- [ ] **Step 5: 新增繁體中文最小模板，不包含 remember-me、AdminLTE 或 storefront layout。**
- [ ] **Step 6: 執行 feature tests。**
- [ ] **Step 7: 回寫 OpenSpec Tasks 3.5–3.7 為 `[x]`。**

### Task 9: 實作 Admin Artisan commands（對應 4.1–4.4）

**Files:**
- Create: `app/console/commands/admin_create.go`
- Create: `app/console/commands/admin_reset_password.go`
- Create: `app/console/commands/admin_unlock.go`
- Modify: `bootstrap/app.go` 或現有 console registration 檔案
- Create: `tests/integration/admin_command_test.go`

**Interfaces:**
- Commands: `admin:create`、`admin:reset-password`、`admin:unlock`
- Password only hidden prompt; no password option/argument.
- Operator identity injected from runtime OS username.

- [ ] **Step 1: 先確認 Goravel v1.18 hidden prompt contract，並新增 command registration／secret exposure tests。**
- [ ] **Step 2: 執行 `make test` 確認命令註冊與 secret tests 先失敗。**
- [ ] **Step 3: 實作三個 commands，使用 maintenance service。**
- [ ] **Step 4: 註冊 commands；不修改 Seeder。**
- [ ] **Step 5: 執行 Docker 內 command smoke tests；輸出不得包含密碼、hash、Session ID 或 cookie。**
- [ ] **Step 6: 回寫 OpenSpec Tasks 4.1–4.4 為 `[x]`。**

### Task 10: 實作設定、routes wiring 與 README（對應 5.1–5.4）

**Files:**
- Create: `config/admin_auth.go`
- Modify: `.env.example`
- Modify: `routes/web.go`
- Modify: `README.md`
- Create: `tests/feature/admin_auth_config_test.go`
- Create: `tests/infrastructure/admin_secret_exposure_test.go`

- [ ] **Step 1: 新增 infrastructure tests，預設值為 idle 30、failure 10、lock 15，並檢查 `.env.example` 無帳號／密碼。**
- [ ] **Step 2: 執行 `make test` 確認設定測試先失敗。**
- [ ] **Step 3: 實作 `config/admin_auth.go` 與 env placeholders。**
- [ ] **Step 4: 更新 README 目前狀態、單一管理員 policy、Docker command 使用與無 Web 重設。**
- [ ] **Step 5: 新增 security regression，掃描 response、output、audit metadata 與 log。**
- [ ] **Step 6: 執行 feature/infrastructure tests。**
- [ ] **Step 7: 回寫 OpenSpec Tasks 5.1–5.4 為 `[x]`。**

### Task 11: 完成整體驗證（對應 6.1–6.5）

**Files:**
- 可能無新增 code；驗證與修正會直接修改導致失敗的既有檔案。

- [ ] **Step 1: 執行 `make fmt`。**
- [ ] **Step 2: 執行 `make test`，確認 feature、integration、infrastructure 與 member tests 全部通過。**
- [ ] **Step 3: 執行 `make lint`。**
- [ ] **Step 4: 執行 `make up`、`make migrate`、`make seed`；確認 `/health`、migration idempotency、Seed 無管理員憑證。**
- [ ] **Step 5: 執行三個 admin command 的 Docker smoke flow；不得建立預設帳號或密碼。**
- [ ] **Step 6: 對照 spec 每個 Requirement／Scenario 與已完成 tests；修正任何 task/README/spec 不一致。**
- [ ] **Step 7: 回寫 OpenSpec Tasks 6.1–6.5 為 `[x]`。**

## 完成條件

- OpenSpec 32/32 tasks 完成。
- `make fmt`、`make test`、`make lint` 通過。
- MariaDB migration 可重跑且無 foreign keys。
- 管理員建立與維護只由 Docker 主機 commands 執行。
- member/health routes 行為不回歸。
- 不洩漏密碼、hash、Session ID、cookie 或 CSRF token。
