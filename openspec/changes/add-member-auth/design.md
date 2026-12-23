# Design

## Context

目前專案只有 project foundation：MariaDB 11.4、資料庫 Session driver、hash、mail、validation、queue 與固定 Docker workflow。Bootstrap 尚未註冊 auth provider，repository 也沒有會員 migration、model、route 或驗證狀態。動機與可觀察範圍見 `proposal.md` 與兩份 delta specs。

現有 database Session table 只有 `id`、`payload`、`last_activity`，無法按會員撤銷其他 Session，也無法區分一般登入與記住我期限。因此會員驗證需要增加專用 metadata，而不是把會員 ID 與密碼驗證只放進可任意替換的 cookie payload。

## Goals / Non-Goals

**Goals:**

- 建立單一會員主體與 Email／LINE provider identity。
- 將帳號驗證、密碼、Session、rate limit 與外部 provider 狀態以 transaction 與唯一約束保護。
- 以 interface 隔離 LINE、reCAPTCHA、Email delivery 與未來刪除阻擋條件，測試不依賴真實外部服務。
- 保持 endpoint 回應精簡，錯誤訊息不揭露帳號存在、provider token、query 或底層錯誤。
- 所有資料庫變更以 MariaDB 11.4 真實 integration tests 驗證，不加入 foreign key。

**Non-Goals:**

- 不建立管理員 authentication、後台會員管理或 AdminLTE。
- 不實作 checkout；只公開後續交易可使用的會員資格判斷。
- 不建立商品、訂單、會員地址、紅利、會員等級或 reCAPTCHA 模組授權 UI。
- 不在測試或開發環境要求 LINE、Google 與 production SMTP 真實憑證。

## Decisions

### 1. 使用會員專屬 domain service，不讓 controller 直接操作 framework Session 或 database

`MemberAuthenticationService` 處理 register、login、logout、password reset、email verification、LINE callback；`MemberIdentityService` 處理 profile、provider binding、停用、重啟與刪除。Controller 只負責 validation、service 呼叫與 HTTP 回應。

替代方案是把邏輯直接放入 controllers，或直接依賴 Goravel auth guard。前者容易散佈 session、query 與 token 處理；後者目前無法單獨覆蓋 LINE 綁定、Email 驗證狀態、不同 Session policy 與 provider-neutral identity。若 framework provider 在實作時能提供相容的 primitives，service 仍可在內部採用，但交易規則不得外露到 controller。

### 2. 會員與 provider identity 使用獨立 tables 與唯一約束

主要 schema：

```text
members
  id
  email
  verified_email
  password_hash
  name
  phone
  birthday
  gender
  email_verified_at
  disabled_at
  anonymized_at
  timestamps

member_identities
  id
  member_id
  provider
  provider_subject
  timestamps
  UNIQUE(provider, provider_subject)
  INDEX(member_id)

member_tokens
  id
  member_id
  purpose
  token_hash
  expires_at
  consumed_at
  created_at
  UNIQUE(token_hash)
  INDEX(member_id, purpose)
```

`email` 保存目前登入候選，`verified_email` 是 nullable normalized unique key；只有驗證成功才寫入 `verified_email`，讓多個未驗證會員可收到驗證信，避免用「Email 已存在」回應造成帳號枚舉。驗證 transaction 以唯一約束處理競爭，失敗者不改狀態。

不使用 foreign keys；service 在 transaction 內驗證關聯存在，索引與 unique constraint 負責查詢及併發完整性。刪除採停用與匿名化，不依賴 cascade。

### 3. LINE 合併採明確 pending binding，而非 provider Email 直接合併

LINE callback 先驗證 `state`、nonce／provider response 與 provider subject，再尋找 `member_identities`：

```text
LINE callback
  -> provider subject 已存在? 登入既有 member
  -> 不存在 + 回傳已驗證 email? 仍建立 pending verification
  -> 完成 Email 驗證
       -> email 屬於既有 member? 將 LINE identity 綁到原 member
       -> email 尚無 member? 建立或完成 LINE member
  -> transaction + unique constraint
```

state、nonce 與 callback transaction metadata 使用短期單次 token，hash 後保存或放入受保護且可撤銷的 server-side Session state。OAuth callback 不接受 provider 回傳的 Email 作為所有權證明。

替代方案是直接相信 LINE Email 並合併，風險是 provider 資料遭竊或變更後接管既有帳號；因此選擇稍多一步的 Email 驗證。

### 4. token 一律以高熵 random value 產生，資料庫只保存 hash

Email 驗證、密碼重設與 OAuth state 都使用 cryptographically secure random value。持久化只保存 SHA-256 hash；收到 token 時重新 hash 查詢。成功、重複使用、撤銷、過期都透過 transaction 更新 `consumed_at` 或刪除 state，避免同一 token 競爭使用。

密碼以 Goravel Hash facade 散列，過程不記錄原始密碼或散列值。會員不揭露帳號存在的 endpoint（密碼重設、驗證信重送、登入）使用一致訊息與可接受的 timing shape。

### 5. Session table 保留現有 driver，會員 policy 使用額外 metadata

新增 `member_sessions`：

```text
member_sessions
  id
  session_id
  member_id
  remember
  last_activity
  expires_at
  revoked_at
  created_at
  UNIQUE(session_id)
  INDEX(member_id)
  INDEX(expires_at)
```

一般登入為 2 小時、記住我為 30 天。因基礎 driver 的 GC 只讀單一 configured lifetime，session config 的 GC 上限會覆蓋最長期限，但每次會員請求都由 `MemberSessionService` 強制檢查 `member_sessions.expires_at`；過期或撤銷立即視為未登入並銷毀 application session。密碼變更時保留目前 Session（若指定）並撤銷其他紀錄；登出只撤銷目前 Session，停用撤銷全部。

替代方案是修改 Session driver 直接查會員欄位。那會把 framework storage 與 business model 耦合，且破壞既有 foundation compatibility contract；額外 metadata 能保持 driver 可重用。

### 6. Rate limit 使用 MariaDB counter rows 與 transaction

新增 `member_rate_limits`，以 hash key（action＋正規化帳號識別／IP）、window end、attempt count 與可選 locked-until 保存狀態。更新使用 transaction／row lock，避免兩個請求同時穿過最後配額。

預設：

- 註冊：每 IP 每小時 5 次。
- 驗證信：每會員每 60 秒一次、每日 5 次。
- 登入：帳號識別＋IP 連續 10 次失敗、鎖定 15 分鐘。

不使用 process memory，確保 container restart 與多 instance 行為一致；目前數值仍由 config 驅動，後續 system settings 可覆寫。

### 7. reCAPTCHA 透過 capability gate 與 provider adapter

`RecaptchaVerifier` 對應 Google verify API；`RecaptchaPolicy` 決定某 action 是否授權、是否啟用及 threshold。請求只有同時滿足以下條件才取得／提交 token：

1. 供應方授權開關為 true。
2. action feature 開關為 true。
3. Site Key 與 Secret Key 齊備。

在 `add-module-settings` 完成前，預設 policy 固定回傳未授權／停用。授權與後台設定完成後可替換 policy，不修改 auth service。provider timeout／network failure 記 log＋metric 並 fail open；明確的低分或 invalid token fail closed。記錄不包含 token 或 secret。

### 8. LINE 與 reCAPTCHA 共用可替換 HTTP client boundary

OAuth、token exchange、profile exchange、reCAPTCHA verification 不在 controller 內直接發 request。Service 依賴 provider interface；production adapter 使用具 timeout 的 named HTTP client，測試以 deterministic fake 回應。Production secrets 只讀 `.env`／Secret Manager，不進 DB。

### 9. 帳號刪除使用可擴充 blocker policy 與不可逆匿名化

`MemberDeletionService` 先要求 re-authentication（密碼或 LINE re-auth），再詢問所有已註冊的 `MemberDeletionBlocker`。目前沒有訂單／退貨／退款模組，因此 blocker 集合可為空；後續領域模組依此 interface 回報進行中資料，不修改匿名化核心。

成功刪除在 transaction 中撤銷 Sessions、清除 provider identities 與敏感 token、作廢紅利的未來 hook，並將姓名、電話、Email、`verified_email`、生日等直接識別欄位改為不可逆隨機匿名值。歷史交易表不由此 proposal 刪除，後續帳本服務只能保留匿名化 member ID。

### 10. SSR 最小頁面先遵循既有 placeholder，不引入主題 build

註冊、登入、驗證通知、密碼重設與個人資料頁使用既有 Goravel view path、繁體中文與純 HTML／表單；加入 Tailwind／Alpine 與完整 `classic` layout 留給 storefront 提案。所有 state-changing form 走 CSRF 與 method protection，不用 GET 改變帳號狀態。

## Risks / Trade-offs

- [已驗證 Email 的唯一性與未驗證重複註冊] → 使用 nullable `verified_email` unique key；只有驗證後才鎖定唯一性。
- [LINE callback 重複或被竄改] → state／nonce 單次使用、短期有效、transaction 綁定 provider subject。
- [LINE Email 與既有帳號碰撞] → 不自動合併，強制完成 Email 驗證後才 binding。
- [Session metadata 與 framework session diverge] → middleware 同時驗證兩者；metadata 過期時銷毀 framework session。
- [reCAPTCHA 供應商故障造成全站拒登] → 只對 timeout／network failure fail open，產生 alert；invalid token 與低分仍拒絕。
- [多 instance 下 rate limit 競爭] → 使用 MariaDB unique row 與 transaction／row lock，不依賴 process memory。
- [後續訂單模組未存在，刪除阻擋不完整] → 以 blocker contract 先定義擴充點；上線前須在訂單、退貨、退款提案逐一實作並驗證。
- [匿名化後 Email 釋出] → 使用新匿名值與 unique constraint，保留不可關聯的 member ID，不修改歷史交易金額與發票內容。

## Migration Plan

1. 以新 migration 建立會員、identity、token、session metadata、rate limit 與 security event tables；不修改既有 infrastructure table 的既有欄位語意。
2. migration、seed 與 model tests 先針對 MariaDB test service 驗證建立、rollback、unique collision 與 transaction rollback。
3. auth service、routes、templates 與設定逐步接入；feature tests 使用 fake mail／LINE／reCAPTCHA provider。
4. 在開發環境以 `.env.example` placeholders 啟動；正式 LINE／Google credentials 與 SMTP 不納入 repo。
5. 驗收完成後更新 README 的可用狀態，再封存 change。

Rollback：

- 尚未上線時回滾到上一個 migration、移除新 routes/config provider 與本 change 的程式即可。
- 已有會員資料後不得直接 drop tables；需新提案定義資料備份、token／session 撤銷及匿名化 migration rollback。
- 若外部 provider 故障，LINE Login 與 reCAPTCHA 可由環境功能開關停用，不回滾會員 Email／密碼功能。

## Open Questions

- `add-module-settings` 的授權資料模型尚未存在；本提案只定義 `RecaptchaPolicy` 與預設拒絕行為，不猜測商家設定資料表。
