# Proposal

## Why

ShopYou 的會員現在尚無可用的身分、登入或帳號生命週期；後續商品購買、購物車、訂單與後台會員管理都需要一個可驗證且不洩漏個資的會員基礎。此提案先建立第一版會員驗證契約，讓未登入瀏覽與登入後交易能被後續提案安全接上。

## What Changes

- 新增會員 Email／密碼註冊、登入、登出，以及繁體中文 SSR 表單。
- 新增 Email 驗證、驗證信重送與單次使用、具時效的密碼重設流程。
- 新增 LINE Login OAuth flow，並將 LINE identity 安全綁定至既有會員帳號；相同 Email 不得未驗證就合併。
- 新增會員 Session 管理、記住我、密碼變更後撤銷其他 Session，以及停用會員拒絕登入。
- 新增基本 rate limiting：註冊、驗證信重送與登入失敗鎖定；對外不揭露帳號是否存在。
- 新增 Google reCAPTCHA v3 的 provider adapter、action／threshold 設定與 fail-open alert contract；未經模組授權時不得載入或驗證。
- 新增會員個人資料與密碼管理，以及停用／匿名化所需的帳號生命週期。
- 新增 MariaDB migrations、seed-safe test fixtures、feature／integration tests 與安全的 environment placeholders。
- 保留後續 checkout 使用的「可否購買」判斷契約，要求會員已登入且 Email 已驗證，但不實作 checkout。

## Capabilities

### New Capabilities

- `member-authentication`: Email／密碼與 LINE 登入、Email 驗證、密碼重設、Session、rate limit 與 reCAPTCHA。
- `member-identity`: 單一會員身分、登入提供者綁定、Email 唯一性、個人資料、帳號停用及匿名化契約。

### Modified Capabilities

- None.

## Impact

- `database/migrations/`：新增會員、登入 provider、驗證 token、rate limit 與稽核所需的 infrastructure-neutral schema；不建立 foreign keys。
- `app/models/`、`app/services/`、`app/http/controllers/`：新增會員、驗證、Session、LINE OAuth 與 reCAPTCHA 行為。
- `app/http/middleware/`、`routes/`：新增會員 Session 載入、訪客／會員路由保護及 CSRF／validation wiring。
- `resources/`：新增最小 SSR 會員註冊、登入、驗證、密碼重設與個人資料頁；不建立完整 storefront theme。
- `config/`、`.env.example`：新增 LINE Login、reCAPTCHA、Email 驗證、rate limit 與 Session policy placeholders。
- `tests/feature/`、`tests/integration/`、`tests/infrastructure/`：新增驗證流程、LINE 綁定、rate limit、Session、MariaDB uniqueness／rollback 與 secret exposure tests。
- `.github`、`README.md`：僅在實作完成後更新已核准操作說明，不在此 proposal 階段修改程式或產品規格。

### 範圍外

- 管理員驗證與後台會員管理。
- `add-module-settings` 尚未完成的付費模組授權、後台設定 UI 與操作稽核。
- 商品、購物車、結帳、訂單、會員地址、紅利與會員等級。
- AdminLTE 或完整 storefront theme／asset pipeline。
- 社交登入除 LINE Login 外的 providers。
- 正式 LINE／Google 憑證啟用、production SMTP 與 Cloud Run 部署。
