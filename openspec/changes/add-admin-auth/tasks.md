# Tasks

## 1. 測試基礎與管理員資料模型

- [x] 1.1 先新增 Admin unit tests，覆蓋帳號 trim／大小寫正規化、至少 8 碼英數密碼、空帳號與無效密碼；驗證 `make test` 的新增 tests 先失敗。
- [x] 1.2 先新增 migration integration tests，覆蓋 `admins`、`admin_sessions`、`admin_rate_limits`、`admin_security_events` tables／indexes、唯一管理員帳號、migration rollback 與無 foreign keys；驗證新增 tests 先因缺少 schema 失敗。
- [x] 1.3 新增 idempotent MariaDB migration，建立管理員驗證四表與必要 unique／index；驗證 migration integration tests 通過且 `make migrate` 可重跑。
- [x] 1.4 新增 `Admin`、Session、rate-limit、security-event models 與 repositories，另加 deterministic test cleanup helpers；驗證 repository tests 只清理 `mariadb-test` 且一般查詢可用。
- [x] 1.5 新增並發建立唯一管理員的 integration test；驗證兩個併發請求只能留下一筆管理員且 loser 不覆寫原資料。

## 2. 憑證、登入鎖定與安全稽核

- [x] 2.1 先新增 AdminCredentialsService tests，覆蓋正確登入、錯誤帳號／密碼相同錯誤、成功清除失敗、10 次失敗鎖定 15 分鐘及鎖定期間正確密碼仍被拒絕；驗證新增 tests 先失敗。
- [x] 2.2 實作獨立 `AdminRateLimiter`，其 key 只保存 `admin-login` keyspace 的 hash；驗證原子並發測試不超過最後配額且不影響 `member_rate_limits`。
- [x] 2.3 實作 Admin Security Event service／repository，覆蓋登入成功、登入失敗、鎖定、登出、Session 撤銷與主機帳號維護；驗證 metadata 不包含密碼、hash、Session ID、cookie 或完整 request。
- [x] 2.4 實作 Admin credential service 與無差別登入錯誤；驗證 service unit tests 全部通過。
- [x] 2.5 先新增 create／reset-password integration tests，覆蓋唯一管理員、密碼雜湊、相同 input 不建立第二筆、密碼更新與撤銷所有 Session；驗證 tests 先失敗。
- [x] 2.6 在 transaction 內實作建立唯一管理員與密碼重設，audit 失敗時 rollback；驗證成功路徑、並發與 transaction rollback tests 通過。
- [x] 2.7 實作解除登入鎖定 service，按現行唯一管理員清除相關 rate-limit state；驗證解除後可重新開始計數並留下 audit。

## 3. 管理員 Session 與 HTTP 邊界

- [x] 3.1 先新增 AdminSessionService tests，覆蓋一般 30 分鐘 sliding expiry、Touch、過期、撤銷、登出與密碼重設後全部失效；驗證新增 tests 先失敗。
- [x] 3.2 實作 AdminSessionService／repository 並使用可注入 clock；驗證 unit 與 MariaDB integration tests 通過。
- [ ] 3.3 先新增 middleware feature tests，覆蓋有效 `admin_id` 載入 context、過期／撤銷／不存在 admin 拒絕、會員 Session 不授權及 handler 不執行；驗證新增 tests 先失敗。
- [x] 3.4 實作 `admin:session` 與 `admin:guest` middleware，於有效請求更新 last activity／expiry；驗證 middleware feature tests 通過且 member routes 行為不變。
- [ ] 3.5 先新增 `/admin/login`、`POST /admin/login`、`POST /admin/logout` 與 `/admin/status` feature tests，覆蓋 200／302、CSRF、一般化錯誤、沒有 remember-me、Session fixation 保護與已登入 redirect；驗證新增 tests 先失敗。
- [ ] 3.6 實作管理員 auth／status controllers 與 Session helper，登入成功先 `Regenerate(true)` 再建立 metadata；驗證 feature tests 通過。
- [ ] 3.7 新增繁體中文最小 `resources/views/admin/login.tmpl` 與 `status.tmpl`，不引入 AdminLTE；驗證頁面不顯示 remember-me、敏感值、AdminLTE 或 storefront layout。

## 4. 主機端 Artisan 命令

- [ ] 4.1 先確認 Goravel v1.18 console command 與 hidden prompt contract，並新增 `admin:create`、`admin:reset-password`、`admin:unlock` command tests；驗證命令註冊與 password 不出現在 argument 或 output 的測試先失敗。
- [ ] 4.2 實作三個 Artisan commands，密碼只由 hidden prompt 取得，operator 由 runtime OS identity 注入；驗證有效、無效、重複建立與 unlock 命令測試通過。
- [ ] 4.3 將 commands 註冊至 bootstrap／Artisan wiring，不加入 seed；驗證 Docker 內 `make shell` 可列出三個 commands 且 `make seed` 不建立管理員。
- [ ] 4.4 新增 command secret-exposure 與 failure tests，覆蓋輸出、log 與 audit；驗證明文密碼、hash、Session ID 與 cookie 不出現。

## 5. 設定、路由 wiring 與文件

- [ ] 5.1 新增 `ADMIN_SESSION_IDLE_MINUTES`、`ADMIN_LOGIN_MAX_FAILURES`、`ADMIN_LOGIN_LOCK_MINUTES` infrastructure config tests；驗證預設為 30、10、15 且 `.env.example` 不包含管理員帳號或密碼。
- [ ] 5.2 實作 `config/admin_auth.go`、`.env.example` placeholders 與 routes wiring；驗證設定測試及既有 member／health routes 測試通過。
- [ ] 5.3 更新 `README.md` 目前狀態、單一管理員登入 policy、Docker 內 command 使用方式及不提供 Web 密碼重設；驗證文件命令只使用 Makefile／專案 launcher，且無預設帳號或密碼。
- [ ] 5.4 新增 security regression tests，掃描 admin HTTP response、command output、audit metadata 與 log；驗證密碼、hash、Session ID、cookie、CSRF token 不外洩。

## 6. 整體驗證與交付

- [ ] 6.1 執行 `make fmt`，驗證 Go source 皆為 gofmt 格式。
- [ ] 6.2 執行 `make test`，驗證 feature、integration、infrastructure 與既有 member auth tests 全部通過。
- [ ] 6.3 執行 `make lint`，驗證固定版 golangci-lint 通過且沒有未處理錯誤。
- [ ] 6.4 執行 `make up`、`make migrate`、`make seed`、`/health` 與 admin command smoke flow；驗證 foundation contract、migration idempotency 與 Seed 無管理員憑證。
- [ ] 6.5 對照 `admin-authentication` 每個 Requirement／Scenario 與 tests，確認 OpenSpec task、README 與實作一致。

## Workflow follow-up

- 完成 code review、OpenSpec validation 與上列驗證後封存此 change，將 `admin-authentication` delta specs 同步至主規格。
- 封存後確認 active changes、主規格與 README 狀態一致，再決定 merge 或 PR。
