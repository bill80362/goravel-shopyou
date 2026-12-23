# Proposal

## Why

ShopYou 已完成會員驗證，但目前沒有獨立的後台管理員身份與登入保護，後續 AdminLTE、商品管理、模組設定與系統設定都無法安全地限制為超級管理員操作。此 change 先建立單一超級管理員的帳號、登入 Session、主機端帳號維護與稽核契約，讓後續後台功能可直接接上穩定的 authorization boundary。

## What Changes

- 新增獨立的單一超級管理員身份資料，不與會員帳號、會員 Session 或 LINE identity 共用。
- 新增帳號／密碼登入、登出與繁體中文 SSR 登入頁；管理員密碼規則與會員相同，至少 8 碼且包含英文字母與數字。
- 新增管理員 Session policy：閒置 30 分鐘過期、不提供記住我，密碼變更後撤銷其他 Session。
- 新增管理員登入 rate limit：同一正規化帳號識別與 IP 連續失敗 10 次後鎖定 15 分鐘，成功登入清除失敗計數，對外回應不洩漏帳號是否存在。
- 新增受保護的 `admin` route guard 與管理員上下文，供後續後台 routes 重用；本 change 僅提供驗證後的最小狀態頁，不建立完整後台骨架。
- 新增只能由主機執行的命令，用於首次建立唯一超級管理員、重設密碼與解除登入鎖定；不得寫死預設密碼或加入 Seed。
- 新增管理員登入成功／失敗、鎖定、登出、密碼重設、Session 撤銷與帳號維護稽核；密碼與 Session 識別資訊不得寫入一般 log 或 audit metadata。
- 新增 MariaDB schema、repository、service、middleware、CLI、feature／integration／infrastructure tests 與 environment-driven policy settings。
- 更新 README 的目前狀態與管理員驗證操作說明，移除「會員功能仍待封存」的過時敘述。

## Capabilities

### New Capabilities

- `admin-authentication`: 單一超級管理員的帳號密碼登入、短效 Session、登入失敗鎖定、後台 route guard、主機端帳號維護與安全稽核。

### Modified Capabilities

- None.

## Impact

- `database/migrations/`：新增管理員、管理員 Session、rate limit 與 audit schema，不建立 foreign keys。
- `app/models/`、`app/repositories/`、`app/services/`：新增管理員身份、憑證、Session、rate limit 與 audit 行為。
- `app/http/controllers/`、`app/http/middleware/`、`routes/`：新增管理員登入／登出、guest guard、protected guard 與最小狀態頁。
- `app/console/`、command registration 與 `artisan` wiring：新增主機端管理員建立、密碼重設及解除鎖定命令。
- `resources/views/`：新增獨立的最小管理員登入與狀態模板，不引入 AdminLTE 資產。
- `config/`、`.env.example`：新增管理員 Session 與登入鎖定的可調預設值，不提供預設帳號或密碼。
- `tests/feature/`、`tests/integration/`、`tests/infrastructure/`：驗證 credentials、Session、鎖定、唯一管理員、CLI、MariaDB rollback／concurrency 與 secret exposure。
- `README.md`：同步目前功能狀態與管理員帳號維護方式。

## 範圍外

- AdminLTE、後台導覽與 dashboard。
- 商品、會員查詢、系統設定、模組設定與其他後台 CRUD。
- 多位管理員、角色、RBAC、2FA、Email 密碼重設、OAuth 或記住我。
- 正式環境部署、Secret Manager、Cloud Run 與 production credential provisioning。
