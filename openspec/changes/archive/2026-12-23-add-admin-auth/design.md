# Design

## Context

ShopYou 已有會員登入基礎，包含資料庫 Session metadata、bcrypt-compatible Goravel hash facade、以資料庫保存 rate-limit state、transactions 與 CSRF-protected SSR forms。管理員驗證需要沿用這些可驗證模式，但必須維持獨立的 identity、Session、rate-limit keyspace 與 audit subject，避免會員憑證或 middleware 被誤用於後台授權。

本 change 只建立後台驗證邊界，不建立 AdminLTE、dashboard 或正式業務 route。所有專案測試與 format／lint 命令仍必須透過 `make` 與 Docker 執行。

## Goals / Non-Goals

**Goals:**

- 提供單一超級管理員的帳號／密碼驗證、登入／登出與可重用的 route guard。
- 以資料庫 transaction 保證密碼更新、Session 撤銷與 audit 一致。
- 讓管理員帳號只能由主機端命令建立或維護，並避免預設密碼進入 Seed、程式或文件。
- 讓管理員與會員使用相同安全品質但不同資料與授權邊界。

**Non-Goals:**

- 不建立 AdminLTE、後台 CRUD、dashboard、RBAC、2FA 或多管理員協作。
- 不提供 Web password reset、remember me、OAuth、會員停用或帳號刪除流程。
- 不建立共享的 generic auth abstraction；目前只抽象兩個身份各自需要的行為。
- 不把管理員命令與生產環境 provisioning、deployment 或 secret distribution 自動化。

## Decisions

### 1. 管理員資料與會員資料完全分表

新增 `admins`、`admin_sessions`、`admin_rate_limits` 與 `admin_security_events`。`admins` 保存正規化後的唯一帳號與 password hash；Session 表只保存 application Session ID、管理員 ID、最後活動、到期與撤銷時間；rate-limit 表保存 hash 後的 key，不保存原始帳號與 IP；audit 表只保存允許的事件 metadata。

此方案比在 `members` 加 `is_admin` 或沿用會員 Session 更能保證 authorization boundary 清楚，也避免未來會員匿名化、停用或 provider identity 影響唯一管理員。代價是少量重複的 repository/service 程式，但風險低且符合這個階段的單一責任。

### 2. 單一管理員由資料庫 unique invariant 與 transaction 共同保證

帳號欄位建立 unique index，並在建立命令的 transaction 內先確認總筆數為零再插入。兩個併發建立命令若競爭，第二個會得到唯一約束或明確「已存在」錯誤，不得覆寫原帳號。

只依應用程式計數不足以防止競爭，因此保留資料庫 unique 約束；仍不使用 foreign keys，關聯一致性由 transaction、repository 與測試維護。

### 3. 密碼與 Session 由同一 credential/service 邊界控制

密碼驗證與修改使用 Goravel `Hash` service，密碼規則集中在 Admin password validation。登入先檢查 rate limit，再以一般化錯誤回應憑證失敗；成功時清除該 key 的失敗狀態。登入 controller 對 application Session 執行 `Regenerate(true)`，再建立 `admin_sessions` metadata，最後只在 application Session 寫入 `admin_id`。

密碼重設命令不接受 password option；密碼透過 hidden prompt 取得，避免出現在 shell history、process arguments、一般日誌與測試輸出。服務層在 transaction 內更新 password hash、撤銷所有管理員 Session 並寫入 audit。

### 4. 管理員 Session 採 sliding 30 分鐘且不可 remember

`AdminSessionService` 使用 `ADMIN_SESSION_IDLE_MINUTES=30` 計算 `expires_at`。每次受保護請求由 middleware 先解析並核對 `admin_sessions`、再延長最後活動與到期時間。登入頁不呈現記住我，controller 也不接受此行為。

不直接只依 application Session framework 的 lifetime，因 `SESSION_LIFETIME` 是 GC 保留上限；管理員自有 metadata 才能立即撤銷所有 Session 並提供可測試的 30 分鐘 policy。

### 5. Rate limit 使用獨立 hash keyspace

管理員 rate limit key 由 `admin-login:<normalized account>:<client IP>` 組成後 hash 儲存。預設 10 次失敗、15 分鐘鎖定，設定為 `ADMIN_LOGIN_MAX_FAILURES` 與 `ADMIN_LOGIN_LOCK_MINUTES`。成功登入清除該組合，主機 unlock 命令只清理目前唯一管理員的管理員登入 key space。

不共用 `member_rate_limits`，避免會員與管理員帳號輸入產生相同 key、互相鎖定，或讓解除會員限制同時影響後台。

### 6. 主機命令是唯一帳號維護入口

新增 Artisan commands `admin:create`、`admin:reset-password` 與 `admin:unlock`。commands 只負責解析 hidden input、取得非敏感 host operator identity，實際 validation、transaction 與 audit 由 services 執行。建立或重設命令不接受或讀取硬編碼預設密碼，不加入 Seeder。

Web 只提供登入與登出，不建立 forgot-password 或 reset route。主機命令可由後續部署環境的 host access policy 控管；本 change 不提供遠端 IAM 或 Secret Manager。

### 7. Guest 與 authenticated middleware 分離

`admin:guest` middleware 只處理管理員登入頁；若存在有效 `admin_sessions`，導向 `/admin/status`。`admin:session` middleware 驗證 `admin_id`、Session 未過期且未撤銷、管理員仍存在，更新活動時間，將 `Admin` 放入 context 後才執行 handler。

會員 middleware 及 `/member/*` routes 不變。`/admin/status` 是唯一的新受保護頁，作為 apply 階段驗證 guard 與 context 的最小可觀察面，不先建立 AdminLTE layout。

### 8. 安全 audit 是驗證與命令成功的一部分

成功與可歸因的拒絕事件包含事件名稱、結果、時間、admin ID（若安全可得）、actor type 與非敏感 actor ID。禁止寫入明文密碼、password hash、application Session ID、cookie、CSRF token 或完整登入 request。

登入憑證錯誤不能讓 audit 寫入揭露不存在帳號；此情況可只記 `actor_type=anonymous` 與 rate-limit key hash。當 audit 在 credential mutation transaction 中失敗時，整個 mutation rollback，避免出現無法追溯的密碼變更。

### 9. 測試分層

- Unit tests：帳號正規化、密碼規則、無差別錯誤、Session 逾時與 rate-limit state transition，使用可注入 clock。
- Feature tests：登入頁、CSRF、登入／登出 redirect、member session 拒絕、Session fixation 保護與 `/admin/status` middleware。
- MariaDB integration tests：唯一管理員並發建立、migration rollback、rate-limit atomicity、密碼更新與撤銷／audit transaction rollback。
- Infrastructure tests：Seed 不建立管理員、`.env.example` 沒有帳號或密碼值、log／response／audit 不含敏感欄位。

所有測試只操作 `mariadb-test`，沿用專案既有 test cleanup helpers，且不得把開發資料庫當 test fixture。

## Risks / Trade-offs

- [Risk] 與會員驗證存在相似 Session、rate-limit 與 audit 程式。→ 先保持獨立，僅在後續至少第三個身份域出現時才評估 generic abstraction。
- [Risk] 管理員 Session metadata 尚未刪除過期資料，長期累積。→ 本 change 先依撤銷與 expiry query 不使用過期資料；定期清理由後續維運／資料保存提案處理。
- [Risk] 主機命令的 operator identity 來源可能不一致。→ command 取得 runtime OS username 並注入 service；測試使用固定 actor，audit 不依該字串進行授權。
- [Risk] hidden prompt 的 console API 需符合 Goravel 1.18 contract。→ apply 第一階段先鎖定 command interface 與測試，再實作業務 service，避免已完成核心邏輯後才發現輸入 API 不相容。
- [Risk] 後台登入與後續 AdminLTE layout 可能需調整模板路徑。→ 使用獨立 `resources/views/admin/` 命名空間，後續替換 layout 不改驗證 service。

## Migration Plan

1. 新增 idempotent MariaDB migration 建立四個管理員驗證表、indexes 與 unique constraints；不加入 foreign keys。
2. 先在 `mariadb-test` 驗證 Up、Down、rollback 與並發 unique constraint，再執行 `make migrate` 驗證開發環境相容性。
3. 部署時先執行 migration，再建立唯一管理員；`admin:create` 失敗不得部分建立資料。
4. Rollback 時若還未建立正式資料，migration `Down` 依相反順序刪除四表；若資料已存在，先由人工作業確認備份與影響，再回滾程式與 schema。
5. 此 change 不含 production migration、管理員 credential 建立或 deployment；這些操作需要人工作業核准。

## Open Questions

- None。後續 AdminLTE layout 與管理員帳號的正式值不影響本 change 的 specs、設計或任務切分。
